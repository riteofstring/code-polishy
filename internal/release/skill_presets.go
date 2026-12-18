package release

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"slices"

	"github.com/riteofstring/code-polishy/internal/policy"
	"github.com/riteofstring/code-polishy/internal/strictjson"
)

const (
	SkillPresetPath         = "templates/skill-presets.json"
	SkillPresetVersion      = 1
	MaximumSkillPresetBytes = 64 << 10
)

type SkillPresetCatalog struct {
	PresetVersion int           `json:"presetVersion"`
	Presets       []SkillPreset `json:"presets"`
}

type SkillPreset struct {
	Name          string              `json:"name"`
	DefaultSkill  string              `json:"defaultSkill"`
	Lock          SkillPackLock       `json:"lock"`
	StarterConfig policy.SkillsPolicy `json:"starterConfig"`
}

func ParseSkillPresetCatalog(data []byte) (SkillPresetCatalog, error) {
	if len(data) == 0 || len(data) > MaximumSkillPresetBytes {
		return SkillPresetCatalog{}, fmt.Errorf("%s exceeds the %d-byte bound", SkillPresetPath, MaximumSkillPresetBytes)
	}
	catalog := SkillPresetCatalog{}
	if err := strictjson.Decode(data, &catalog); err != nil {
		return SkillPresetCatalog{}, fmt.Errorf("parse %s: %w", SkillPresetPath, err)
	}
	if catalog.PresetVersion != SkillPresetVersion {
		return SkillPresetCatalog{}, fmt.Errorf("%s records unsupported presetVersion %d", SkillPresetPath, catalog.PresetVersion)
	}
	seen := map[string]bool{}
	for index := range catalog.Presets {
		if err := validateSkillPreset(&catalog.Presets[index], seen); err != nil {
			return SkillPresetCatalog{}, err
		}
		seen[catalog.Presets[index].Name] = true
	}
	return catalog, nil
}

func validateSkillPreset(preset *SkillPreset, seen map[string]bool) error {
	if !skillIdentifierPattern.MatchString(preset.Name) {
		return fmt.Errorf("%s preset name %q must be a lowercase identifier", SkillPresetPath, preset.Name)
	}
	if seen[preset.Name] {
		return fmt.Errorf("%s declares duplicate preset %q", SkillPresetPath, preset.Name)
	}
	if err := ValidateSkillPackLock(preset.Lock); err != nil {
		return fmt.Errorf("%s preset %q: %w", SkillPresetPath, preset.Name, err)
	}
	if preset.Lock.Name != preset.Name {
		return fmt.Errorf("%s preset %q lock name %q must match preset name", SkillPresetPath, preset.Name, preset.Lock.Name)
	}
	preset.Lock = CanonicalizeSkillPacks([]SkillPackLock{preset.Lock})[0]
	if !slices.ContainsFunc(preset.Lock.Skills, func(skill SkillDescriptor) bool {
		return skill.ID == preset.DefaultSkill
	}) {
		return fmt.Errorf("%s preset %q defaultSkill %q is not declared in its lock skills", SkillPresetPath, preset.Name, preset.DefaultSkill)
	}
	return validateSkillPresetStarterConfig(*preset)
}

func validateSkillPresetStarterConfig(preset SkillPreset) error {
	if len(preset.StarterConfig.Packs) != 1 || preset.StarterConfig.Packs[0].Name != preset.Name {
		return fmt.Errorf("%s preset %q starterConfig.packs must declare only %q", SkillPresetPath, preset.Name, preset.Name)
	}
	if preset.StarterConfig.Default == nil || preset.StarterConfig.Default.Pack != preset.Name || preset.StarterConfig.Default.Skill != preset.DefaultSkill {
		return fmt.Errorf("%s preset %q starterConfig.default must target %s/%s", SkillPresetPath, preset.Name, preset.Name, preset.DefaultSkill)
	}
	if len(preset.StarterConfig.Rules) != 0 {
		return fmt.Errorf("%s preset %q starterConfig.rules must be empty", SkillPresetPath, preset.Name)
	}
	return validateSkillPresetStarterDetails(preset)
}

func validateSkillPresetStarterDetails(preset SkillPreset) error {
	if phase := preset.StarterConfig.Default.Phase; phase != "" {
		if err := policy.ValidateSkillPhase(phase); err != nil {
			return fmt.Errorf("%s preset %q starterConfig.default.%w", SkillPresetPath, preset.Name, err)
		}
	}
	if approval := preset.StarterConfig.Packs[0].Approval; approval != nil {
		if approval.ApprovedBy == "" || approval.Version != preset.Lock.Version {
			return fmt.Errorf("%s preset %q starterConfig approval must match lock version %s", SkillPresetPath, preset.Name, preset.Lock.Version)
		}
	}
	return nil
}

func ReadAuthenticatedSkillPresets(repoRoot, policyRoot string) (SkillPresetCatalog, error) {
	manifest, err := authenticatedPresetManifest(repoRoot, policyRoot)
	if err != nil {
		return SkillPresetCatalog{}, err
	}
	handle, err := os.OpenRoot(policyRoot)
	if err != nil {
		return SkillPresetCatalog{}, fmt.Errorf("open policy root: %w", err)
	}
	defer handle.Close()
	data, err := readCapabilityFile(handle, SkillPresetPath, MaximumSkillPresetBytes)
	if err != nil {
		return SkillPresetCatalog{}, fmt.Errorf("read %s: %w", SkillPresetPath, err)
	}
	sum := sha256.Sum256(data)
	digest := hex.EncodeToString(sum[:])
	if digest != manifest.SkillPresetSHA256 || !manifestRecordsCapabilityFile(manifest, SkillPresetPath, digest) {
		return SkillPresetCatalog{}, fmt.Errorf("%s does not match the authenticated release identity", SkillPresetPath)
	}
	return ParseSkillPresetCatalog(data)
}

func authenticatedPresetManifest(repoRoot, policyRoot string) (Manifest, error) {
	manifest, installed, err := ReadManifest(policyRoot)
	if err != nil {
		return Manifest{}, err
	}
	if !installed {
		return Manifest{}, fmt.Errorf("skill presets require an installed Code Polishy release manifest at %s", policyRoot)
	}
	if manifest.ManifestVersion < 9 {
		return Manifest{}, fmt.Errorf("installed release manifest version %d does not authenticate %s", manifest.ManifestVersion, SkillPresetPath)
	}
	if repoRoot == "" {
		return manifest, nil
	}
	lock, present, err := ReadLock(repoRoot)
	if err != nil {
		return Manifest{}, err
	}
	if !present {
		return Manifest{}, fmt.Errorf("skill presets require %s in %s", LockFilename, repoRoot)
	}
	if err := manifest.Satisfies(lock); err != nil {
		return Manifest{}, err
	}
	return manifest, nil
}

func FindSkillPreset(catalog SkillPresetCatalog, name string) (SkillPreset, error) {
	for _, preset := range catalog.Presets {
		if preset.Name == name {
			return preset, nil
		}
	}
	return SkillPreset{}, errors.New("unknown skill preset " + fmt.Sprintf("%q", name))
}
