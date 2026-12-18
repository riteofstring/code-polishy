package pack

import (
	"archive/zip"
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/riteofstring/code-polishy/internal/release"
)

func buildTestSkillZip(t *testing.T, entries map[string]string) ([]byte, string) {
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
	data := buf.Bytes()
	sum := sha256.Sum256(data)
	return data, hex.EncodeToString(sum[:])
}

func validTestSkillPackEntries() map[string]string {
	return map[string]string{
		"skill-pack.json": `{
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
    },
    {
      "id": "builder",
      "entrypoint": "builder/SKILL.md",
      "scripts": ["builder/scripts/gate.py"],
      "canInvokeSiblingSkills": true,
      "supportsRoutingControl": true,
      "directInvocation": "builder --no-skills"
    }
  ]
}`,
		"supervise/SKILL.md":      "# Supervise\n",
		"builder/SKILL.md":        "# Builder\n",
		"builder/scripts/gate.py": "#!/usr/bin/env python3\nprint('ok')\n",
	}
}

func buildTestLockEntry(t *testing.T, archiveBytes []byte, archiveSHA string) release.SkillPackLock {
	t.Helper()
	files, err := ExtractSkillZip(archiveBytes)
	if err != nil {
		t.Fatal(err)
	}
	tree, err := BuildSkillTree(files, "https://example.invalid/skills.zip")
	if err != nil {
		t.Fatal(err)
	}
	return LockEntryFromSkillTree(tree, "https://example.invalid/skills.zip", archiveSHA, int64(len(archiveBytes)))
}

func TestSkillPackInstallVerifyAndCorruptRecovery(t *testing.T) {
	t.Parallel()
	archiveBytes, archiveSHA := buildTestSkillZip(t, validTestSkillPackEntries())
	lockEntry := buildTestLockEntry(t, archiveBytes, archiveSHA)

	dataRoot := filepath.Join(t.TempDir(), "skill-packs")
	t.Cleanup(func() { makeWritable(dataRoot) })
	repoRoot := t.TempDir()

	verified, err := InstallSkillPackBytes(dataRoot, repoRoot, lockEntry, archiveBytes)
	if err != nil {
		t.Fatalf("InstallSkillPackBytes failed: %v", err)
	}
	entrypoint, scripts, ok := verified.SkillPaths("builder")
	if !ok || !strings.HasSuffix(entrypoint, filepath.FromSlash("builder/SKILL.md")) || len(scripts) != 1 || !strings.HasSuffix(scripts[0], filepath.FromSlash("builder/scripts/gate.py")) {
		t.Fatalf("unexpected skill paths: ok=%v entrypoint=%q scripts=%v", ok, entrypoint, scripts)
	}
	for _, entry := range verified.Receipt.Files {
		wantExec := entry.Path == "builder/scripts/gate.py"
		if entry.Executable != wantExec {
			t.Fatalf("file %s executable=%v, want %v", entry.Path, entry.Executable, wantExec)
		}
	}

	reverified, err := VerifyInstalledSkillPack(dataRoot, repoRoot, lockEntry)
	if err != nil || reverified.Root != verified.Root {
		t.Fatalf("VerifyInstalledSkillPack failed: %v", err)
	}

	drifted := lockEntry
	drifted.Skills = append([]release.SkillDescriptor(nil), lockEntry.Skills...)
	drifted.Skills[0].DirectInvocation = "builder"
	if _, err := VerifyInstalledSkillPack(dataRoot, repoRoot, drifted); err == nil || !strings.Contains(err.Error(), "descriptors do not match") {
		t.Fatalf("expected descriptor drift error, got %v", err)
	}

	makeWritable(verified.Root)
	if err := os.WriteFile(filepath.Join(verified.Root, "supervise", "SKILL.md"), []byte("# Tampered\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := InstallSkillPackBytes(dataRoot, repoRoot, lockEntry, archiveBytes); err == nil || !strings.Contains(err.Error(), verified.Root) || !strings.Contains(err.Error(), "./code-polishyw setup") {
		t.Fatalf("expected fail-closed corruption error with path and recovery instruction, got %v", err)
	}
	makeWritable(verified.Root)
	if err := os.RemoveAll(verified.Root); err != nil {
		t.Fatal(err)
	}
	if _, err := InstallSkillPackBytes(dataRoot, repoRoot, lockEntry, archiveBytes); err != nil {
		t.Fatalf("re-install after removing corrupt tree failed: %v", err)
	}
}

func TestSkillPackRejectsAmbientAndSymlinkedRoots(t *testing.T) {
	t.Parallel()
	archiveBytes, archiveSHA := buildTestSkillZip(t, validTestSkillPackEntries())
	lockEntry := buildTestLockEntry(t, archiveBytes, archiveSHA)

	repoRoot := t.TempDir()
	ambientRepoStore := filepath.Join(repoRoot, ".agents", "skills", "sub")
	if _, err := ValidateSkillPackRoot(ambientRepoStore, repoRoot); err == nil || !strings.Contains(err.Error(), "ambient skill directory") {
		t.Fatalf("expected ambient repo skill directory rejection, got %v", err)
	}

	realDir := filepath.Join(repoRoot, ".agents", "skills")
	if err := os.MkdirAll(realDir, 0o755); err != nil {
		t.Fatal(err)
	}
	symlinkStore := filepath.Join(t.TempDir(), "redirected-store")
	if err := os.Symlink(realDir, symlinkStore); err != nil {
		t.Skipf("symlink unavailable: %v", err)
	}
	if _, err := ValidateSkillPackRoot(symlinkStore, repoRoot); err == nil || !strings.Contains(err.Error(), "ambient skill directory") {
		t.Fatalf("expected symlinked ambient store rejection, got %v", err)
	}

	goodStore := filepath.Join(t.TempDir(), "store")
	outside := t.TempDir()
	if err := os.MkdirAll(goodStore, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outside, filepath.Join(goodStore, lockEntry.Name)); err != nil {
		t.Skipf("symlink unavailable: %v", err)
	}
	if _, err := InstallSkillPackBytes(goodStore, repoRoot, lockEntry, archiveBytes); err == nil || !strings.Contains(err.Error(), "not a regular directory") {
		t.Fatalf("expected symlinked store ancestor rejection, got %v", err)
	}
}

func TestSkillPackArchiveBoundsAndRejections(t *testing.T) {
	t.Parallel()
	withReceipt := validTestSkillPackEntries()
	withReceipt[ReceiptFilename] = "{}"
	zipBytes, _ := buildTestSkillZip(t, withReceipt)
	if _, err := ExtractSkillZip(zipBytes); err == nil || !strings.Contains(err.Error(), ReceiptFilename) {
		t.Fatalf("expected pre-existing receipt rejection, got %v", err)
	}

	wrapped := map[string]string{
		"repo-v1/skill-pack.json":    validTestSkillPackEntries()["skill-pack.json"],
		"repo-v1/supervise/SKILL.md": "# Supervise\n",
	}
	wrappedBytes, _ := buildTestSkillZip(t, wrapped)
	files, err := ExtractSkillZip(wrappedBytes)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := BuildSkillTree(files, "wrapped.zip"); err == nil || !strings.Contains(err.Error(), "at the root") {
		t.Fatalf("expected wrapped root rejection, got %v", err)
	}

	colliding := validTestSkillPackEntries()
	colliding["supervise/skill.md"] = "# Duplicate case\n"
	collidingBytes, _ := buildTestSkillZip(t, colliding)
	if _, err := ExtractSkillZip(collidingBytes); err == nil || !strings.Contains(err.Error(), "case-colliding") {
		t.Fatalf("expected case-collision rejection, got %v", err)
	}

	tooMany := validTestSkillPackEntries()
	for i := 0; i <= MaxSkillTreeFiles; i++ {
		tooMany[fmt.Sprintf("extra/f-%04d.txt", i)] = "x"
	}
	tooManyBytes, _ := buildTestSkillZip(t, tooMany)
	if _, err := ExtractSkillZip(tooManyBytes); err == nil || !strings.Contains(err.Error(), "limit") {
		t.Fatalf("expected max-file limit rejection, got %v", err)
	}
}

func TestSkillPackInspectOutputDirSafety(t *testing.T) {
	t.Parallel()
	sourceDir := t.TempDir()
	for rel, content := range validTestSkillPackEntries() {
		target := filepath.Join(sourceDir, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(target, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	repoRoot := t.TempDir()

	if _, err := InspectSkillSource(sourceDir, filepath.Join(repoRoot, "inspect-out"), repoRoot); err == nil || !strings.Contains(err.Error(), "outside repository root") {
		t.Fatalf("expected repo-internal inspect output rejection, got %v", err)
	}

	existingDir := t.TempDir()
	if _, err := InspectSkillSource(sourceDir, existingDir, repoRoot); err == nil || !strings.Contains(err.Error(), "already exists") {
		t.Fatalf("expected existing inspect output rejection, got %v", err)
	}

	freshOut := filepath.Join(t.TempDir(), "audit-dir")
	inspection, err := InspectSkillSource(sourceDir, freshOut, repoRoot)
	if err != nil {
		t.Fatalf("InspectSkillSource failed: %v", err)
	}
	if inspection.OutputDir != freshOut || len(inspection.Scripts) != 1 || inspection.Scripts[0] != "builder/scripts/gate.py" {
		t.Fatalf("unexpected inspection result: %+v", inspection)
	}
	if _, err := os.Stat(filepath.Join(freshOut, "supervise", "SKILL.md")); err != nil {
		t.Fatalf("expected extracted file in inspection dir: %v", err)
	}
}
