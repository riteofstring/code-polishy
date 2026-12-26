package release

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const fixtureSkillPresets = `{
  "presetVersion": 1,
  "presets": [
    {
      "name": "riteofstring-skills",
      "defaultSkill": "supervise",
      "lock": {
        "name": "riteofstring-skills",
        "version": "1.0.0",
        "treeDigest": "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa",
        "archive": {
          "url": "https://example.invalid/riteofstring-skills-1.0.0.zip",
          "sha256": "bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb",
          "size": 1024
        },
        "skills": [
          {
            "id": "supervise",
            "canInvokeSiblingSkills": true,
            "supportsRoutingControl": true,
            "directInvocation": "supervise"
          }
        ]
      },
      "starterConfig": {
        "packs": [
          {
            "name": "riteofstring-skills",
            "approval": {
              "approvedBy": "<owner>",
              "version": "1.0.0"
            }
          }
        ],
        "default": {
          "pack": "riteofstring-skills",
          "skill": "supervise"
        },
        "rules": []
      }
    }
  ]
}
`

func TestSkillPackLockCanonicalizationPreservationAndSizeCap(t *testing.T) {
	t.Parallel()
	repo := t.TempDir()
	baseLock := indexedLockFixture("9.9.9", exampleDigest)
	if bytes.Contains(RenderLock(baseLock), []byte("skillPacks")) {
		t.Fatal("empty skillPacks must be omitted for backward compatibility")
	}
	if err := WriteLock(repo, baseLock); err != nil {
		t.Fatal(err)
	}
	originalBytes, err := os.ReadFile(filepath.Join(repo, LockFilename))
	if err != nil {
		t.Fatal(err)
	}

	withPacks := baseLock
	withPacks.SkillPacks = []SkillPackLock{
		{
			Name:       "zeta-skills",
			Version:    "1.0.0",
			TreeDigest: strings.Repeat("1", 64),
			Archive:    SkillPackArchive{URL: "https://example.invalid/zeta.zip", SHA256: strings.Repeat("2", 64), Size: 512},
			Skills: []SkillDescriptor{
				{ID: "z-skill", DirectInvocation: "z-skill"},
				{ID: "a-skill", DirectInvocation: "a-skill"},
			},
		},
		{
			Name:       "alpha-skills",
			Version:    "2.0.0",
			TreeDigest: strings.Repeat("3", 64),
			Archive:    SkillPackArchive{URL: "https://example.invalid/alpha.zip", SHA256: strings.Repeat("4", 64), Size: 512},
			Skills: []SkillDescriptor{
				{ID: "supervise", CanInvokeSiblingSkills: true, SupportsRoutingControl: true, DirectInvocation: "supervise"},
			},
		},
	}
	if err := WriteLock(repo, withPacks); err != nil {
		t.Fatal(err)
	}
	loaded, present, err := ReadLock(repo)
	if err != nil || !present {
		t.Fatalf("ReadLock failed: present=%v err=%v", present, err)
	}
	if len(loaded.SkillPacks) != 2 || loaded.SkillPacks[0].Name != "alpha-skills" || loaded.SkillPacks[1].Name != "zeta-skills" {
		t.Fatalf("skillPacks not canonically sorted: %+v", loaded.SkillPacks)
	}
	if loaded.SkillPacks[1].Skills[0].ID != "a-skill" || loaded.SkillPacks[1].Skills[1].ID != "z-skill" {
		t.Fatalf("skill descriptors not canonically sorted: %+v", loaded.SkillPacks[1].Skills)
	}
	if !sameCapabilityRelease(baseLock, loaded) {
		t.Fatal("sameCapabilityRelease must ignore skillPacks changes")
	}
	_ = originalBytes
}

func TestSkillPackLockSizeCapPreservesPriorLock(t *testing.T) {
	t.Parallel()
	repo := t.TempDir()
	baseLock := indexedLockFixture("9.9.9", exampleDigest)
	if err := WriteLock(repo, baseLock); err != nil {
		t.Fatal(err)
	}
	validBytes, err := os.ReadFile(filepath.Join(repo, LockFilename))
	if err != nil {
		t.Fatal(err)
	}
	oversized := baseLock
	oversized.SkillPacks = make([]SkillPackLock, 0, MaxSkillPacks)
	for p := range MaxSkillPacks {
		skills := make([]SkillDescriptor, 0, MaxSkillDescriptorsPerPack)
		for s := range MaxSkillDescriptorsPerPack {
			id := fmt.Sprintf("skill-%02d-%02d", p, s)
			skills = append(skills, SkillDescriptor{
				ID:               id,
				DirectInvocation: id + " --flag=value-padding-to-exceed-32kib-lockfile-cap",
			})
		}
		oversized.SkillPacks = append(oversized.SkillPacks, SkillPackLock{
			Name:       fmt.Sprintf("pack-%02d", p),
			Version:    "1.0.0",
			TreeDigest: strings.Repeat("a", 64),
			Archive:    SkillPackArchive{URL: fmt.Sprintf("https://example.invalid/pack-%02d.zip", p), SHA256: strings.Repeat("b", 64), Size: 1024},
			Skills:     skills,
		})
	}
	if err := WriteLock(repo, oversized); err == nil || !strings.Contains(err.Error(), "byte bound") {
		t.Fatalf("expected oversized lock rejection, got %v", err)
	}
	afterBytes, err := os.ReadFile(filepath.Join(repo, LockFilename))
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(validBytes, afterBytes) {
		t.Fatal("oversized WriteLock did not preserve the prior lock atomically")
	}
}

func TestSkillPresetsAuthenticatedAgainstReleaseIdentity(t *testing.T) {
	t.Parallel()
	dir, manifest := exampleRelease(t)
	repo := t.TempDir()
	if err := WriteLock(repo, indexedManifestLock(manifest)); err != nil {
		t.Fatal(err)
	}
	catalog, err := ReadAuthenticatedSkillPresets(repo, dir)
	if err != nil {
		t.Fatalf("ReadAuthenticatedSkillPresets failed: %v", err)
	}
	preset, err := FindSkillPreset(catalog, "riteofstring-skills")
	if err != nil || preset.DefaultSkill != "supervise" {
		t.Fatalf("FindSkillPreset = %+v, err=%v", preset, err)
	}
	if len(preset.StarterConfig.Packs) != 1 || preset.StarterConfig.Packs[0].Approval == nil || preset.StarterConfig.Packs[0].Approval.Version != "1.0.0" || preset.StarterConfig.Default == nil || preset.StarterConfig.Default.Skill != "supervise" {
		t.Fatalf("unexpected starterConfig: %+v", preset.StarterConfig)
	}

	uninstalled := t.TempDir()
	if _, err := ReadAuthenticatedSkillPresets(repo, uninstalled); err == nil || !strings.Contains(err.Error(), "installed Code Polishy release manifest") {
		t.Fatalf("expected missing manifest rejection, got %v", err)
	}

	if err := os.WriteFile(filepath.Join(dir, filepath.FromSlash(SkillPresetPath)), []byte(`{"presetVersion":1,"presets":[]}`), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := ReadAuthenticatedSkillPresets(repo, dir); err == nil || !strings.Contains(err.Error(), "authenticated release identity") {
		t.Fatalf("expected altered skill-presets.json rejection, got %v", err)
	}

	invalidPhase := strings.Replace(fixtureSkillPresets, `"skill": "supervise"`, `"skill": "supervise", "phase": "invalid"`, 1)
	if _, err := ParseSkillPresetCatalog([]byte(invalidPhase)); err == nil || !strings.Contains(err.Error(), "must be intake, work, or verify") {
		t.Fatalf("expected invalid starterConfig.default.phase rejection, got %v", err)
	}
}

func TestManifestV8IdentityUnchangedByV9SkillPresetField(t *testing.T) {
	t.Parallel()
	data, expected := historicalManifest(t, 8)
	parsed, err := parseLauncherManifest(data, "v8-manifest.json")
	if err != nil {
		t.Fatalf("parseLauncherManifest v8 failed: %v", err)
	}
	if parsed.ManifestVersion != 8 || parsed.Identity() != expected.ReleaseDigest || parsed.Tools.Deadcode != expected.Tools.Deadcode {
		t.Fatalf("v8 manifest identity or deadcode drifted: parsed=%+v expected=%+v", parsed, expected)
	}
}

func TestCheckedInSkillPresetsCatalogIsValid(t *testing.T) {
	t.Parallel()
	data, err := os.ReadFile(filepath.Join("..", "..", filepath.FromSlash(SkillPresetPath)))
	if err != nil {
		t.Fatal(err)
	}
	catalog, err := ParseSkillPresetCatalog(data)
	if err != nil {
		t.Fatalf("ParseSkillPresetCatalog failed on %s: %v", SkillPresetPath, err)
	}
	if len(catalog.Presets) == 0 || catalog.Presets[0].Name != "riteofstring-skills" {
		t.Fatalf("unexpected checked-in presets: %+v", catalog.Presets)
	}
}
