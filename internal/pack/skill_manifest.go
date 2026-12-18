package pack

import (
	"cmp"
	"errors"
	"fmt"
	"slices"

	"github.com/riteofstring/code-polishy/internal/release"
	"github.com/riteofstring/code-polishy/internal/strictjson"
)

const (
	SkillManifestFilename = "skill-pack.json"
	SkillManifestVersion  = 1
)

type SkillManifest struct {
	Schema          string       `json:"$schema,omitempty"`
	ManifestVersion int          `json:"manifestVersion"`
	Name            string       `json:"name"`
	Version         string       `json:"version"`
	Skills          []SkillEntry `json:"skills"`
}

type SkillEntry struct {
	ID                     string   `json:"id"`
	Entrypoint             string   `json:"entrypoint"`
	Scripts                []string `json:"scripts"`
	CanInvokeSiblingSkills bool     `json:"canInvokeSiblingSkills"`
	SupportsRoutingControl bool     `json:"supportsRoutingControl"`
	DirectInvocation       string   `json:"directInvocation"`
}

func ParseSkillManifest(data []byte, source string) (SkillManifest, error) {
	manifest := SkillManifest{}
	if err := strictjson.Decode(data, &manifest); err != nil {
		return SkillManifest{}, fmt.Errorf("parse %s: %w", source, err)
	}
	if err := validateSkillManifest(manifest); err != nil {
		return SkillManifest{}, fmt.Errorf("validate %s: %w", source, err)
	}
	return manifest, nil
}

func validateSkillManifest(manifest SkillManifest) error {
	if manifest.ManifestVersion != SkillManifestVersion {
		return fmt.Errorf("manifestVersion must be %d", SkillManifestVersion)
	}
	if !identifierPattern.MatchString(manifest.Name) {
		return errors.New("name must be a lowercase identifier")
	}
	if !semanticVersionPattern.MatchString(manifest.Version) {
		return errors.New("version must be an exact semantic version")
	}
	if len(manifest.Skills) == 0 || len(manifest.Skills) > release.MaxSkillDescriptorsPerPack {
		return fmt.Errorf("skills must declare 1..%d entries", release.MaxSkillDescriptorsPerPack)
	}
	seenIDs := map[string]bool{}
	for _, skill := range manifest.Skills {
		if err := validateSkillEntry(skill, seenIDs); err != nil {
			return err
		}
		seenIDs[skill.ID] = true
	}
	return nil
}

func validateSkillEntry(skill SkillEntry, seenIDs map[string]bool) error {
	if !identifierPattern.MatchString(skill.ID) {
		return fmt.Errorf("skill id %q must be a lowercase identifier", skill.ID)
	}
	if seenIDs[skill.ID] {
		return fmt.Errorf("duplicate skill id %q", skill.ID)
	}
	if err := validateSkillAssetPath(skill.ID, "entrypoint", skill.Entrypoint); err != nil {
		return err
	}
	seenScripts := map[string]bool{}
	for _, script := range skill.Scripts {
		if err := validateSkillAssetPath(skill.ID, "script", script); err != nil {
			return err
		}
		if seenScripts[script] {
			return fmt.Errorf("skill %q declares duplicate script %q", skill.ID, script)
		}
		seenScripts[script] = true
	}
	return release.ValidateDirectInvocation(skill.ID, skill.DirectInvocation)
}

func validateSkillAssetPath(skillID, kind, relative string) error {
	if err := exactRelativePath(relative); err != nil {
		return fmt.Errorf("skill %q %s: %w", skillID, kind, err)
	}
	if relative == ReceiptFilename || relative == SkillManifestFilename {
		return fmt.Errorf("skill %q %s cannot be %s", skillID, kind, relative)
	}
	return nil
}

func SkillDescriptors(manifest SkillManifest) []release.SkillDescriptor {
	descriptors := make([]release.SkillDescriptor, 0, len(manifest.Skills))
	for _, skill := range manifest.Skills {
		descriptors = append(descriptors, release.SkillDescriptor{
			ID:                     skill.ID,
			CanInvokeSiblingSkills: skill.CanInvokeSiblingSkills,
			SupportsRoutingControl: skill.SupportsRoutingControl,
			DirectInvocation:       skill.DirectInvocation,
		})
	}
	slices.SortFunc(descriptors, func(a, b release.SkillDescriptor) int {
		return cmp.Compare(a.ID, b.ID)
	})
	return descriptors
}
