package release

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"slices"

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
	Name         string        `json:"name"`
	DefaultSkill string        `json:"defaultSkill"`
	Lock         SkillPackLock `json:"lock"`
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
		preset := &catalog.Presets[index]
		if !skillIdentifierPattern.MatchString(preset.Name) {
			return SkillPresetCatalog{}, fmt.Errorf("%s preset name %q must be a lowercase identifier", SkillPresetPath, preset.Name)
		}
		if seen[preset.Name] {
			return SkillPresetCatalog{}, fmt.Errorf("%s declares duplicate preset %q", SkillPresetPath, preset.Name)
		}
		seen[preset.Name] = true
		if err := ValidateSkillPackLock(preset.Lock); err != nil {
			return SkillPresetCatalog{}, fmt.Errorf("%s preset %q: %w", SkillPresetPath, preset.Name, err)
		}
		if preset.Lock.Name != preset.Name {
			return SkillPresetCatalog{}, fmt.Errorf("%s preset %q lock name %q must match preset name", SkillPresetPath, preset.Name, preset.Lock.Name)
		}
		preset.Lock = CanonicalizeSkillPacks([]SkillPackLock{preset.Lock})[0]
		if !slices.ContainsFunc(preset.Lock.Skills, func(skill SkillDescriptor) bool {
			return skill.ID == preset.DefaultSkill
		}) {
			return SkillPresetCatalog{}, fmt.Errorf("%s preset %q defaultSkill %q is not declared in its lock skills", SkillPresetPath, preset.Name, preset.DefaultSkill)
		}
	}
	return catalog, nil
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
