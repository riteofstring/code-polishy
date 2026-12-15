package main

import (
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
