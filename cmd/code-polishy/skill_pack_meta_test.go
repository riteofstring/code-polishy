package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/riteofstring/code-polishy/internal/pack"
	"github.com/riteofstring/code-polishy/internal/release"
)

func TestSkillPackCLIInspectAndSetupMetaCommand(t *testing.T) {
	sourceDir := t.TempDir()
	writeBehaviorReviewCLIFile(t, sourceDir, "skill-pack.json", `{
  "manifestVersion": 1,
  "name": "riteofstring-skills",
  "version": "1.2.0",
  "skills": [
    {
      "id": "supervise",
      "entrypoint": "supervise/SKILL.md",
      "scripts": [],
      "canInvokeSiblingSkills": true,
      "supportsRoutingControl": true,
      "directInvocation": "supervise"
    }
  ]
}`)
	writeBehaviorReviewCLIFile(t, sourceDir, "supervise/SKILL.md", "# Supervise\n")

	repoRoot, policyRoot := newDesignContextCLIRepository(t)
	inspectOut := filepath.Join(t.TempDir(), "audit")

	status, stdout, stderr := captureRunOutput(t, []string{
		"--repo-root", repoRoot, "--policy-root", policyRoot,
		"skill-pack", "inspect", "--source", sourceDir, "--output-dir", inspectOut, "--format", "json",
	})
	if status != 0 || stderr != "" {
		t.Fatalf("skill-pack inspect failed: status=%d stdout=%q stderr=%q", status, stdout, stderr)
	}
	var inspection pack.SkillInspection
	if err := json.Unmarshal([]byte(stdout), &inspection); err != nil {
		t.Fatalf("decode inspection JSON: %v", err)
	}
	if inspection.Manifest.Name != "riteofstring-skills" || inspection.OutputDir != inspectOut {
		t.Fatalf("unexpected inspection: %+v", inspection)
	}

	status, stdout, stderr = captureRunOutput(t, []string{
		"--repo-root", repoRoot, "--policy-root", policyRoot,
		"skill-pack", "setup",
	})
	if status != 0 || stderr != "" {
		t.Fatalf("empty-lock skill-pack setup should exit 0: status=%d stdout=%q stderr=%q", status, stdout, stderr)
	}

	lock := release.Lock{
		LockVersion:        release.LockVersion,
		CodePolishyVersion: "9.9.9",
		ReleaseDigest:      strings.Repeat("a", 64),
		Features:           []string{"javascript-bundle"},
		Publication: &release.LockPublication{
			IndexURL:    "https://example.invalid/release-index.json",
			IndexSHA256: strings.Repeat("b", 64),
			Archives: []release.LockedArchive{
				{Host: "darwin-arm64", URL: "https://example.invalid/darwin-arm64.zip", SHA256: strings.Repeat("c", 64), Size: 100},
				{Host: "darwin-x64", URL: "https://example.invalid/darwin-x64.zip", SHA256: strings.Repeat("c", 64), Size: 100},
				{Host: "linux-arm64", URL: "https://example.invalid/linux-arm64.zip", SHA256: strings.Repeat("c", 64), Size: 100},
				{Host: "linux-x64", URL: "https://example.invalid/linux-x64.zip", SHA256: strings.Repeat("c", 64), Size: 100},
				{Host: "windows-x64", URL: "https://example.invalid/windows-x64.zip", SHA256: strings.Repeat("c", 64), Size: 100},
			},
		},
		SkillPacks: []release.SkillPackLock{
			{
				Name:       "riteofstring-skills",
				Version:    "1.2.0",
				TreeDigest: inspection.TreeDigest,
				Archive:    release.SkillPackArchive{URL: "https://example.invalid/skills.zip", SHA256: strings.Repeat("d", 64), Size: 256},
				Skills:     []release.SkillDescriptor{{ID: "supervise", CanInvokeSiblingSkills: true, SupportsRoutingControl: true, DirectInvocation: "supervise"}},
			},
		},
	}
	if err := release.WriteLock(repoRoot, lock); err != nil {
		t.Fatal(err)
	}
	status, _, stderr = captureRunOutput(t, []string{
		"--repo-root", repoRoot, "--policy-root", policyRoot,
		"skill-pack", "setup", "--offline",
	})
	if status == 0 || !strings.Contains(stderr, "lacks explicit owner approval") {
		t.Fatalf("unapproved skill-pack setup must fail closed: status=%d stderr=%q", status, stderr)
	}
	_ = os.RemoveAll(inspectOut)
}

func TestUpgradePlanSkillPresetAdvisoryReportsUpdatedPresetOnly(t *testing.T) {
	incomingRoot := installedRelease(t, strings.Repeat("e", 40))
	presetJSON := `{
  "presetVersion": 1,
  "presets": [
    {
      "name": "riteofstring-skills",
      "defaultSkill": "supervise",
      "lock": {
        "name": "riteofstring-skills",
        "version": "1.3.0",
        "treeDigest": "` + strings.Repeat("9", 64) + `",
        "archive": {
          "url": "https://example.invalid/riteofstring-skills-1.3.0.zip",
          "sha256": "` + strings.Repeat("8", 64) + `",
          "size": 1024
        },
        "skills": [
          {"id": "supervise", "canInvokeSiblingSkills": true, "supportsRoutingControl": true, "directInvocation": "supervise"}
        ]
      },
      "starterConfig": {
        "packs": [{"name": "riteofstring-skills", "approval": {"approvedBy": "<owner>", "version": "1.3.0"}}],
        "default": {"pack": "riteofstring-skills", "skill": "supervise"},
        "rules": []
      }
    }
  ]
}`
	writeBehaviorReviewCLIFile(t, incomingRoot, release.SkillPresetPath, presetJSON)
	manifest, _, err := release.ReadManifest(incomingRoot)
	if err != nil {
		t.Fatal(err)
	}
	sum := sha256.Sum256([]byte(presetJSON))
	digest := hex.EncodeToString(sum[:])
	manifest.SkillPresetSHA256 = digest
	for i := range manifest.Entries {
		if manifest.Entries[i].Path == release.SkillPresetPath {
			manifest.Entries[i].SHA256 = digest
		}
	}
	manifest.ContentDigest = release.EntriesDigest(manifest.Entries)
	manifest.ReleaseDigest = manifest.Identity()
	encoded, err := json.Marshal(manifest)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(incomingRoot, release.ManifestFilename), encoded, 0o644); err != nil {
		t.Fatal(err)
	}

	var out bytes.Buffer
	printSkillPresetUpdateAdvisories(&out, incomingRoot, []release.SkillPackLock{
		{Name: "riteofstring-skills", Version: "1.2.0", TreeDigest: strings.Repeat("1", 64)},
	})
	if !strings.Contains(out.String(), "ADVISORY skill preset update available: riteofstring-skills 1.2.0 -> 1.3.0") {
		t.Fatalf("expected preset update advisory, got %q", out.String())
	}

	out.Reset()
	printSkillPresetUpdateAdvisories(&out, incomingRoot, []release.SkillPackLock{
		{Name: "riteofstring-skills", Version: "1.3.0", TreeDigest: strings.Repeat("9", 64)},
	})
	if out.Len() != 0 {
		t.Fatalf("expected no advisory when already on latest preset, got %q", out.String())
	}
}
