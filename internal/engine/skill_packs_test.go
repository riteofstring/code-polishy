package engine

import (
	"archive/zip"
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/riteofstring/code-polishy/internal/pack"
	"github.com/riteofstring/code-polishy/internal/policy"
	"github.com/riteofstring/code-polishy/internal/release"
)

func buildEngineTestSkillZip(t *testing.T, packName, version string, entries map[string]string) ([]byte, release.SkillPackLock) {
	t.Helper()
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	for name, content := range entries {
		w, err := zw.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := w.Write([]byte(content)); err != nil {
			t.Fatal(err)
		}
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	archiveBytes := buf.Bytes()
	sum := sha256.Sum256(archiveBytes)
	archiveSHA := hex.EncodeToString(sum[:])
	files, err := pack.ExtractSkillZip(archiveBytes)
	if err != nil {
		t.Fatal(err)
	}
	tree, err := pack.BuildSkillTree(files, "https://example.invalid/"+packName+"-"+version+".zip")
	if err != nil {
		t.Fatal(err)
	}
	return archiveBytes, pack.LockEntryFromSkillTree(tree, "https://example.invalid/"+packName+"-"+version+".zip", archiveSHA, int64(len(archiveBytes)))
}

func makeWritableDir(root string) {
	_ = filepath.WalkDir(root, func(path string, entry os.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		if entry.IsDir() {
			_ = os.Chmod(path, 0o755)
		} else {
			_ = os.Chmod(path, 0o644)
		}
		return nil
	})
}

func writeSkillTestFile(t *testing.T, root, rel, content string) {
	t.Helper()
	target := filepath.Join(root, filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(target, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func newSkillPackEngineRepo(t *testing.T, configJSON string, skillLocks []release.SkillPackLock) (string, string) {
	t.Helper()
	root := t.TempDir()
	dataRoot := filepath.Join(t.TempDir(), "skill-packs")
	t.Cleanup(func() { makeWritableDir(dataRoot) })
	writeSkillTestFile(t, root, ".code-polishy.json", configJSON)
	writeSkillTestFile(t, root, "core/main.go", "package core\n\nfunc Run() {}\n")
	writeSkillTestFile(t, root, "core/main_test.go", "package core\n\nimport \"testing\"\n\nfunc TestRun(t *testing.T) { Run() }\n")
	writeSkillTestFile(t, root, "auth/session.go", "package auth\n\nfunc Login() {}\n")
	writeSkillTestFile(t, root, "auth/session_test.go", "package auth\n\nimport \"testing\"\n\nfunc TestLogin(t *testing.T) { Login() }\n")
	writeSkillTestFile(t, root, "docs/README.md", "# Docs\n")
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
		SkillPacks: skillLocks,
	}
	if err := release.WriteLock(root, lock); err != nil {
		t.Fatal(err)
	}
	gitBehaviorReview(t, root, "init", "-b", "main")
	gitBehaviorReview(t, root, "config", "user.name", "Test")
	gitBehaviorReview(t, root, "config", "user.email", "test@example.invalid")
	gitBehaviorReview(t, root, "add", ".")
	gitBehaviorReview(t, root, "commit", "-m", "Initial")
	return root, dataRoot
}

func TestSkillPackDesignContextSelectionPhasesAndScopedVerification(t *testing.T) {
	t.Parallel()
	mainZip, mainLock := buildEngineTestSkillZip(t, "riteofstring-skills", "1.2.0", map[string]string{
		"skill-pack.json": `{
  "manifestVersion": 1,
  "name": "riteofstring-skills",
  "version": "1.2.0",
  "skills": [
    {"id": "ambition", "entrypoint": "ambition/SKILL.md", "scripts": [], "canInvokeSiblingSkills": false, "supportsRoutingControl": false, "directInvocation": "ambition"},
    {"id": "supervise", "entrypoint": "supervise/SKILL.md", "scripts": [], "canInvokeSiblingSkills": true, "supportsRoutingControl": true, "directInvocation": "supervise"},
    {"id": "builder", "entrypoint": "builder/SKILL.md", "scripts": ["builder/scripts/gate.py"], "canInvokeSiblingSkills": true, "supportsRoutingControl": true, "directInvocation": "builder --no-skills"},
    {"id": "council", "entrypoint": "council/SKILL.md", "scripts": [], "canInvokeSiblingSkills": false, "supportsRoutingControl": false, "directInvocation": "council"}
  ]
}`,
		"ambition/SKILL.md":       "# Ambition\n",
		"supervise/SKILL.md":      "# Supervise\n",
		"builder/SKILL.md":        "# Builder\n",
		"builder/scripts/gate.py": "print('ok')\n",
		"council/SKILL.md":        "# Council\n",
	})
	_, unapprovedLock := buildEngineTestSkillZip(t, "other-skills", "1.0.0", map[string]string{
		"skill-pack.json": `{
  "manifestVersion": 1,
  "name": "other-skills",
  "version": "1.0.0",
  "skills": [
    {"id": "extra", "entrypoint": "extra/SKILL.md", "scripts": [], "canInvokeSiblingSkills": false, "supportsRoutingControl": false, "directInvocation": "extra"}
  ]
}`,
		"extra/SKILL.md": "# Extra\n",
	})

	configJSON := `{
  "version": 4,
  "project": {"kind": "application"},
  "modules": [
    {"name": "core", "paths": ["core/**"]},
    {"name": "auth", "paths": ["auth/**"]}
  ],
  "tests": {
    "paths": ["**/*_test.go"],
    "ownership": [
      {"paths": ["core/*_test.go"], "module": "core", "focusedSuite": "core-unit"},
      {"paths": ["auth/*_test.go"], "module": "auth", "focusedSuite": "auth-unit"}
    ],
    "suites": [
      {"name": "core-unit", "kind": "unit", "scope": "module", "modules": ["core"], "paths": ["core/*_test.go"], "argv": ["go", "test", "./core"]},
      {"name": "auth-unit", "kind": "unit", "scope": "module", "modules": ["auth"], "paths": ["auth/*_test.go"], "argv": ["go", "test", "./auth"]}
    ]
  },
  "skills": {
    "packs": [
      {"name": "riteofstring-skills", "approval": {"approvedBy": "owner", "version": "1.2.0"}},
      {"name": "other-skills"}
    ],
    "default": {"pack": "riteofstring-skills", "skill": "supervise"},
    "rules": [
      {"name": "verify-core", "pack": "riteofstring-skills", "skill": "council", "phase": "verify", "when": {"modules": ["core"]}},
      {"name": "intake-core", "pack": "riteofstring-skills", "skill": "ambition", "phase": "intake", "when": {"paths": ["core/**"]}},
      {"name": "high-risk-auth", "pack": "riteofstring-skills", "skill": "builder", "supersedesDefault": true, "when": {"modules": ["auth"]}}
    ]
  }
}`
	root, dataRoot := newSkillPackEngineRepo(t, configJSON, []release.SkillPackLock{mainLock, unapprovedLock})
	if _, err := pack.InstallSkillPackBytes(dataRoot, root, mainLock, mainZip); err != nil {
		t.Fatal(err)
	}

	eng, err := Open(root, enginePolicyRoot(t), "")
	if err != nil {
		t.Fatal(err)
	}
	eng.SkillPackDataRoot = dataRoot

	coreReport := mustDesignContext(t, eng, ContextRequest{Mode: "files", Files: []string{"core/main.go"}})
	gotSkills := selectedPhaseSkillNames(coreReport)
	wantSkills := []string{"intake:ambition", "work:supervise", "verify:council"}
	if !slices.Equal(gotSkills, wantSkills) {
		t.Fatalf("core skills = %v, want %v", gotSkills, wantSkills)
	}

	authReport := mustDesignContext(t, eng, ContextRequest{Mode: "files", Files: []string{"auth/session.go"}})
	if len(authReport.RepositoryContext.Skills.Selected) != 1 || authReport.RepositoryContext.Skills.Selected[0].Skill != "builder" || authReport.RepositoryContext.Skills.Selected[0].Invocation != "builder --no-skills" {
		t.Fatalf("auth skills = %+v", authReport.RepositoryContext.Skills.Selected)
	}

	docsReport := mustDesignContext(t, eng, ContextRequest{Mode: "files", Files: []string{"docs/README.md"}})
	if len(docsReport.RepositoryContext.Skills.Selected) != 0 {
		t.Fatalf("ordinary doc selection must suppress default skill, got %+v", docsReport.RepositoryContext.Skills.Selected)
	}

	assertSkillPackFullPolicyAndDoctor(t, eng)
}

func mustDesignContext(t *testing.T, eng *Engine, req ContextRequest) Report {
	t.Helper()
	report, err := eng.DesignContext(req)
	if err != nil || len(report.Findings) > 0 || report.RepositoryContext == nil || report.RepositoryContext.Skills == nil {
		t.Fatalf("design-context %+v failed: err=%v findings=%+v ctx=%+v", req, err, report.Findings, report.RepositoryContext)
	}
	return report
}

func selectedPhaseSkillNames(report Report) []string {
	names := make([]string, 0, len(report.RepositoryContext.Skills.Selected))
	for _, s := range report.RepositoryContext.Skills.Selected {
		names = append(names, s.Phase+":"+s.Skill)
	}
	return names
}

func assertSkillPackFullPolicyAndDoctor(t *testing.T, eng *Engine) {
	t.Helper()
	policyFindings := eng.skillPackPolicyFindings()
	if len(policyFindings) != 1 || policyFindings[0].Subject != "other-skills" || policyFindings[0].Check != "policy.skillPack" {
		t.Fatalf("expected exactly one unapproved finding for other-skills in full policy check, got %+v", policyFindings)
	}
	doctorFindings, doctorNotes := eng.skillPackDoctorFindingsAndNotes()
	if len(doctorFindings) != 1 {
		t.Fatalf("expected 1 doctor finding (other-skills unapproved), got %+v", doctorFindings)
	}
	if !slices.ContainsFunc(doctorNotes, func(n string) bool {
		return strings.Contains(n, "riteofstring-skills@1.2.0") && strings.Contains(n, ": verified")
	}) {
		t.Fatalf("expected verified note for riteofstring-skills, got %v", doctorNotes)
	}
	if table := eng.skillPackReviewTable("HEAD"); table == nil || table.Title != "SKILL PACK REVIEW" || len(table.Rows) != 2 {
		t.Fatalf("unexpected skillPackReviewTable: %+v", table)
	}
}

func TestSkillPackDoctorUnverifiedWhenNotInstalled(t *testing.T) {
	t.Parallel()
	_, mainLock := buildEngineTestSkillZip(t, "riteofstring-skills", "1.2.0", map[string]string{
		"skill-pack.json": `{
  "manifestVersion": 1,
  "name": "riteofstring-skills",
  "version": "1.2.0",
  "skills": [
    {"id": "supervise", "entrypoint": "supervise/SKILL.md", "scripts": [], "canInvokeSiblingSkills": true, "supportsRoutingControl": true, "directInvocation": "supervise"}
  ]
}`,
		"supervise/SKILL.md": "# Supervise\n",
	})
	configJSON := `{
  "version": 4,
  "project": {"kind": "application"},
  "modules": [{"name": "core", "paths": ["core/**"]}],
  "tests": {
    "paths": ["core/*_test.go"],
    "ownership": [{"paths": ["core/*_test.go"], "module": "core", "focusedSuite": "core-unit"}],
    "suites": [{"name": "core-unit", "kind": "unit", "scope": "module", "modules": ["core"], "paths": ["core/*_test.go"], "argv": ["go", "test", "./core"]}]
  },
  "skills": {
    "packs": [{"name": "riteofstring-skills", "approval": {"approvedBy": "owner", "version": "1.2.0"}}],
    "default": {"pack": "riteofstring-skills", "skill": "supervise"}
  }
}`
	root, dataRoot := newSkillPackEngineRepo(t, configJSON, []release.SkillPackLock{mainLock})
	eng, err := Open(root, enginePolicyRoot(t), "")
	if err != nil {
		t.Fatal(err)
	}
	eng.SkillPackDataRoot = dataRoot

	findings, notes := eng.skillPackDoctorFindingsAndNotes()
	if len(findings) != 0 {
		t.Fatalf("absent pack must not block doctor in CI/OCI, got findings: %+v", findings)
	}
	if !slices.ContainsFunc(notes, func(n string) bool { return strings.Contains(n, ": unverified") }) {
		t.Fatalf("expected unverified note for absent pack, got %v", notes)
	}

	ctxReport, err := eng.DesignContext(ContextRequest{Mode: "files", Files: []string{"core/main.go"}})
	if err != nil || len(ctxReport.Findings) != 1 || ctxReport.Findings[0].Check != "policy.skillPack" || !strings.Contains(ctxReport.Findings[0].Message, "./code-polishyw setup") {
		t.Fatalf("design-context must fail closed with setup recovery when selected pack is absent, got err=%v findings=%+v", err, ctxReport.Findings)
	}
	_ = policy.ConfigFilename
}
