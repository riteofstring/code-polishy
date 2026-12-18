package pack

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"os"
	"path/filepath"
	"slices"

	"github.com/riteofstring/code-polishy/internal/release"
	"github.com/riteofstring/code-polishy/internal/strictjson"
)

type SkillTree struct {
	Manifest SkillManifest
	Files    []sourceFile
	Receipt  Receipt
}

type SkillInspection struct {
	Manifest    SkillManifest `json:"manifest"`
	TreeDigest  string        `json:"treeDigest"`
	ArchiveSize int64         `json:"archiveSize,omitempty"`
	Files       []string      `json:"files"`
	Scripts     []string      `json:"scripts"`
	OutputDir   string        `json:"outputDir,omitempty"`
}

type VerifiedSkillPack struct {
	Root     string
	Manifest SkillManifest
	Receipt  Receipt
}

func BuildSkillTree(files []sourceFile, sourceLabel string) (SkillTree, error) {
	manifestData, ok := sourceData(files, SkillManifestFilename)
	if !ok {
		return SkillTree{}, fmt.Errorf("%s has no %s at the root", sourceLabel, SkillManifestFilename)
	}
	manifest, err := ParseSkillManifest(manifestData, sourceLabel+"/"+SkillManifestFilename)
	if err != nil {
		return SkillTree{}, err
	}
	executables := map[string]bool{}
	for _, skill := range manifest.Skills {
		if sourceFileByPath(files, skill.Entrypoint) == nil {
			return SkillTree{}, fmt.Errorf("skill %q entrypoint %q is missing from pack", skill.ID, skill.Entrypoint)
		}
		for _, script := range skill.Scripts {
			if sourceFileByPath(files, script) == nil {
				return SkillTree{}, fmt.Errorf("skill %q script %q is missing from pack", skill.ID, script)
			}
			executables[script] = true
		}
	}
	copied := make([]sourceFile, len(files))
	entries := make([]ReceiptEntry, 0, len(files))
	for i, file := range files {
		file.Executable = executables[file.Path]
		copied[i] = file
		sum := sha256.Sum256(file.Data)
		entries = append(entries, ReceiptEntry{
			Path:       file.Path,
			SHA256:     hex.EncodeToString(sum[:]),
			Executable: file.Executable,
		})
	}
	receipt := Receipt{
		ReceiptVersion: 1,
		Name:           manifest.Name,
		Version:        manifest.Version,
		Files:          entries,
	}
	receipt.Digest = receiptDigest(receipt)
	return SkillTree{Manifest: manifest, Files: copied, Receipt: receipt}, nil
}

func LockEntryFromSkillTree(tree SkillTree, archiveURL, archiveSHA256 string, archiveSize int64) release.SkillPackLock {
	return release.SkillPackLock{
		Name:       tree.Manifest.Name,
		Version:    tree.Manifest.Version,
		TreeDigest: tree.Receipt.Digest,
		Archive: release.SkillPackArchive{
			URL:    archiveURL,
			SHA256: archiveSHA256,
			Size:   archiveSize,
		},
		Skills: SkillDescriptors(tree.Manifest),
	}
}

func InspectSkillArchive(ctx context.Context, client *http.Client, rawURL, expectedSHA256, outputDir, repoRoot string) (SkillInspection, release.SkillPackLock, error) {
	archiveBytes, size, err := DownloadSkillArchive(ctx, client, rawURL, expectedSHA256, 0)
	if err != nil {
		return SkillInspection{}, release.SkillPackLock{}, err
	}
	files, err := ExtractSkillZip(archiveBytes)
	if err != nil {
		return SkillInspection{}, release.SkillPackLock{}, err
	}
	tree, err := BuildSkillTree(files, rawURL)
	if err != nil {
		return SkillInspection{}, release.SkillPackLock{}, err
	}
	inspection, err := buildSkillInspection(tree, size, outputDir, repoRoot)
	if err != nil {
		return SkillInspection{}, release.SkillPackLock{}, err
	}
	lockEntry := LockEntryFromSkillTree(tree, rawURL, expectedSHA256, size)
	return inspection, lockEntry, nil
}

func InspectSkillSource(source, outputDir, repoRoot string) (SkillInspection, error) {
	files, err := ReadSkillSourceDir(source)
	if err != nil {
		return SkillInspection{}, err
	}
	tree, err := BuildSkillTree(files, source)
	if err != nil {
		return SkillInspection{}, err
	}
	return buildSkillInspection(tree, 0, outputDir, repoRoot)
}

func buildSkillInspection(tree SkillTree, archiveSize int64, outputDir, repoRoot string) (SkillInspection, error) {
	filePaths := make([]string, 0, len(tree.Files))
	scriptPaths := make([]string, 0)
	for _, file := range tree.Files {
		filePaths = append(filePaths, file.Path)
		if file.Executable {
			scriptPaths = append(scriptPaths, file.Path)
		}
	}
	inspection := SkillInspection{
		Manifest:    tree.Manifest,
		TreeDigest:  tree.Receipt.Digest,
		ArchiveSize: archiveSize,
		Files:       filePaths,
		Scripts:     scriptPaths,
	}
	if outputDir != "" {
		writtenDir, err := writeInspectionDirectory(tree, outputDir, repoRoot)
		if err != nil {
			return SkillInspection{}, err
		}
		inspection.OutputDir = writtenDir
	}
	return inspection, nil
}

func writeInspectionDirectory(tree SkillTree, outputDir, repoRoot string) (string, error) {
	absolute, err := validateInspectionOutputDir(outputDir, repoRoot)
	if err != nil {
		return "", err
	}
	if err := os.MkdirAll(filepath.Dir(absolute), 0o700); err != nil {
		return "", fmt.Errorf("create inspection parent directory: %w", err)
	}
	if err := os.Mkdir(absolute, 0o700); err != nil {
		return "", fmt.Errorf("create inspection output directory: %w", err)
	}
	if err := writeInspectionFiles(absolute, tree.Files); err != nil {
		_ = os.RemoveAll(absolute)
		return "", err
	}
	return absolute, nil
}

func validateInspectionOutputDir(outputDir, repoRoot string) (string, error) {
	absolute, err := filepath.Abs(outputDir)
	if err != nil {
		return "", fmt.Errorf("resolve inspection output directory: %w", err)
	}
	resolved, err := resolvePathAllowMissingLeaf(absolute)
	if err != nil {
		return "", fmt.Errorf("resolve inspection output directory: %w", err)
	}
	if err := rejectAmbientSkillDirectory(resolved, repoRoot); err != nil {
		return "", err
	}
	if err := rejectRepoContainedPath(resolved, repoRoot); err != nil {
		return "", err
	}
	if _, err := os.Lstat(absolute); err == nil {
		return "", fmt.Errorf("inspection output directory already exists: %s", absolute)
	} else if !errors.Is(err, os.ErrNotExist) {
		return "", fmt.Errorf("inspect output directory %s: %w", absolute, err)
	}
	return absolute, nil
}

func rejectRepoContainedPath(resolved, repoRoot string) error {
	if repoRoot == "" {
		return nil
	}
	absRepo, err := filepath.Abs(repoRoot)
	if err != nil {
		return nil
	}
	resolvedRepo, err := resolvePathAllowMissingLeaf(absRepo)
	if err != nil {
		return nil
	}
	if isPathWithin(resolvedRepo, resolved) {
		return fmt.Errorf("inspection output directory %s must be outside repository root %s", resolved, resolvedRepo)
	}
	return nil
}

func writeInspectionFiles(root string, files []sourceFile) error {
	for _, file := range files {
		target := filepath.Join(root, filepath.FromSlash(file.Path))
		if err := os.MkdirAll(filepath.Dir(target), 0o700); err != nil {
			return err
		}
		mode := os.FileMode(0o600)
		if file.Executable {
			mode = 0o700
		}
		if err := os.WriteFile(target, file.Data, mode); err != nil {
			return err
		}
	}
	return nil
}

func InstallSkillPackFromArchive(ctx context.Context, client *http.Client, dataRoot, repoRoot string, expected release.SkillPackLock) (VerifiedSkillPack, error) {
	if err := release.ValidateSkillPackLock(expected); err != nil {
		return VerifiedSkillPack{}, err
	}
	if verified, exists, err := checkExistingSkillInstall(dataRoot, repoRoot, expected); err != nil || exists {
		return verified, err
	}
	archiveBytes, _, err := DownloadSkillArchive(ctx, client, expected.Archive.URL, expected.Archive.SHA256, expected.Archive.Size)
	if err != nil {
		return VerifiedSkillPack{}, err
	}
	return InstallSkillPackBytes(dataRoot, repoRoot, expected, archiveBytes)
}

func checkExistingSkillInstall(dataRoot, repoRoot string, expected release.SkillPackLock) (VerifiedSkillPack, bool, error) {
	resolvedRoot, err := ValidateSkillPackRoot(dataRoot, repoRoot)
	if err != nil {
		return VerifiedSkillPack{}, false, err
	}
	target, err := SkillPackInstalledRoot(resolvedRoot, repoRoot, expected.Name, expected.Version, expected.TreeDigest)
	if err != nil {
		return VerifiedSkillPack{}, false, err
	}
	return existingSkillInstall(resolvedRoot, repoRoot, target, expected)
}

func InstallSkillPackBytes(dataRoot, repoRoot string, expected release.SkillPackLock, archiveBytes []byte) (VerifiedSkillPack, error) {
	if err := release.ValidateSkillPackLock(expected); err != nil {
		return VerifiedSkillPack{}, err
	}
	if int64(len(archiveBytes)) != expected.Archive.Size {
		return VerifiedSkillPack{}, fmt.Errorf("skill pack archive size mismatch: got %d bytes, want %d", len(archiveBytes), expected.Archive.Size)
	}
	sum := sha256.Sum256(archiveBytes)
	if hex.EncodeToString(sum[:]) != expected.Archive.SHA256 {
		return VerifiedSkillPack{}, fmt.Errorf("skill pack archive sha256 mismatch")
	}
	resolvedRoot, err := ValidateSkillPackRoot(dataRoot, repoRoot)
	if err != nil {
		return VerifiedSkillPack{}, err
	}
	unlock, err := acquireSkillStoreLock(resolvedRoot)
	if err != nil {
		return VerifiedSkillPack{}, err
	}
	defer unlock()
	target, err := SkillPackInstalledRoot(resolvedRoot, repoRoot, expected.Name, expected.Version, expected.TreeDigest)
	if err != nil {
		return VerifiedSkillPack{}, err
	}
	if verified, exists, err := existingSkillInstall(resolvedRoot, repoRoot, target, expected); err != nil {
		return VerifiedSkillPack{}, err
	} else if exists {
		return verified, nil
	}
	return publishSkillArchiveLocked(resolvedRoot, repoRoot, target, expected, archiveBytes)
}

func existingSkillInstall(resolvedRoot, repoRoot, target string, expected release.SkillPackLock) (VerifiedSkillPack, bool, error) {
	if _, err := os.Lstat(target); errors.Is(err, os.ErrNotExist) {
		return VerifiedSkillPack{}, false, nil
	} else if err != nil {
		return VerifiedSkillPack{}, false, err
	}
	verified, err := VerifyInstalledSkillPack(resolvedRoot, repoRoot, expected)
	if err != nil {
		return VerifiedSkillPack{}, false, fmt.Errorf("installed skill pack at %s is corrupt (%w); safely remove that read-only directory and re-run ./code-polishyw setup", target, err)
	}
	return verified, true, nil
}

func publishSkillArchiveLocked(resolvedRoot, repoRoot, target string, expected release.SkillPackLock, archiveBytes []byte) (VerifiedSkillPack, error) {
	tree, err := buildVerifiedSkillTreeFromArchive(expected, archiveBytes)
	if err != nil {
		return VerifiedSkillPack{}, err
	}
	staging, err := stageSkillTree(resolvedRoot, target, expected, tree)
	if err != nil {
		return VerifiedSkillPack{}, err
	}
	return commitStagedSkillTree(resolvedRoot, repoRoot, staging, target, expected)
}

func buildVerifiedSkillTreeFromArchive(expected release.SkillPackLock, archiveBytes []byte) (SkillTree, error) {
	files, err := ExtractSkillZip(archiveBytes)
	if err != nil {
		return SkillTree{}, err
	}
	tree, err := BuildSkillTree(files, expected.Archive.URL)
	if err != nil {
		return SkillTree{}, err
	}
	if err := verifySkillTreeMatchesLock(tree, expected); err != nil {
		return SkillTree{}, err
	}
	return tree, nil
}

func stageSkillTree(resolvedRoot, target string, expected release.SkillPackLock, tree SkillTree) (string, error) {
	if err := checkStoreAncestors(resolvedRoot, expected.Name, expected.Version); err != nil {
		return "", err
	}
	if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
		return "", err
	}
	staging, err := os.MkdirTemp(resolvedRoot, ".skill-pack-candidate-")
	if err != nil {
		return "", err
	}
	if err := populateAndFreezeStage(staging, expected, tree); err != nil {
		makeWritable(staging)
		_ = os.RemoveAll(staging)
		return "", err
	}
	return staging, nil
}

func populateAndFreezeStage(staging string, expected release.SkillPackLock, tree SkillTree) error {
	if err := writeSkillCandidate(staging, tree); err != nil {
		return err
	}
	if _, err := verifySkillDirectory(staging, expected); err != nil {
		return err
	}
	return freezeTreeContents(staging, tree.Receipt)
}

func commitStagedSkillTree(resolvedRoot, repoRoot, staging, target string, expected release.SkillPackLock) (VerifiedSkillPack, error) {
	if err := os.Rename(staging, target); err != nil {
		makeWritable(staging)
		_ = os.RemoveAll(staging)
		if verified, verifyErr := VerifyInstalledSkillPack(resolvedRoot, repoRoot, expected); verifyErr == nil {
			return verified, nil
		}
		return VerifiedSkillPack{}, err
	}
	if err := os.Chmod(target, 0o555); err != nil {
		makeWritable(target)
		_ = os.RemoveAll(target)
		return VerifiedSkillPack{}, err
	}
	return VerifyInstalledSkillPack(resolvedRoot, repoRoot, expected)
}

func verifySkillTreeMatchesLock(tree SkillTree, expected release.SkillPackLock) error {
	if tree.Manifest.Name != expected.Name || tree.Manifest.Version != expected.Version {
		return fmt.Errorf("skill pack manifest identity %s@%s does not match lock %s@%s", tree.Manifest.Name, tree.Manifest.Version, expected.Name, expected.Version)
	}
	if tree.Receipt.Digest != expected.TreeDigest {
		return fmt.Errorf("skill pack %s@%s treeDigest %s does not match lock %s", expected.Name, expected.Version, tree.Receipt.Digest, expected.TreeDigest)
	}
	return compareSkillDescriptors(SkillDescriptors(tree.Manifest), expected.Skills, expected.Name)
}

func compareSkillDescriptors(actual, expected []release.SkillDescriptor, packName string) error {
	expectedSorted := slices.Clone(expected)
	slices.SortFunc(expectedSorted, func(a, b release.SkillDescriptor) int {
		if a.ID < b.ID {
			return -1
		}
		if a.ID > b.ID {
			return 1
		}
		return 0
	})
	if !slices.Equal(actual, expectedSorted) {
		return fmt.Errorf("skill pack %s manifest descriptors do not match locked descriptors", packName)
	}
	return nil
}

func writeSkillCandidate(staging string, tree SkillTree) error {
	for _, file := range tree.Files {
		destination := filepath.Join(staging, filepath.FromSlash(file.Path))
		if err := os.MkdirAll(filepath.Dir(destination), 0o755); err != nil {
			return err
		}
		mode := os.FileMode(0o644)
		if file.Executable {
			mode = 0o755
		}
		if err := os.WriteFile(destination, file.Data, mode); err != nil {
			return err
		}
	}
	encoded, err := json.MarshalIndent(tree.Receipt, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(staging, ReceiptFilename), append(encoded, '\n'), 0o644)
}

func VerifyInstalledSkillPack(dataRoot, repoRoot string, expected release.SkillPackLock) (VerifiedSkillPack, error) {
	if err := release.ValidateSkillPackLock(expected); err != nil {
		return VerifiedSkillPack{}, err
	}
	target, err := SkillPackInstalledRoot(dataRoot, repoRoot, expected.Name, expected.Version, expected.TreeDigest)
	if err != nil {
		return VerifiedSkillPack{}, err
	}
	return verifySkillDirectory(target, expected)
}

func verifySkillDirectory(root string, expected release.SkillPackLock) (VerifiedSkillPack, error) {
	canonical, err := canonicalDirectory(root)
	if err != nil {
		return VerifiedSkillPack{}, err
	}
	receipt, err := verifySkillReceiptFiles(canonical, expected)
	if err != nil {
		return VerifiedSkillPack{}, err
	}
	manifest, err := verifyInstalledSkillManifest(canonical, expected, receipt)
	if err != nil {
		return VerifiedSkillPack{}, err
	}
	return VerifiedSkillPack{Root: canonical, Manifest: manifest, Receipt: receipt}, nil
}

func verifySkillReceiptFiles(canonical string, expected release.SkillPackLock) (Receipt, error) {
	receipt, err := readSkillReceiptBounded(canonical)
	if err != nil {
		return Receipt{}, err
	}
	if receipt.Name != expected.Name || receipt.Version != expected.Version || receipt.Digest != expected.TreeDigest {
		return Receipt{}, fmt.Errorf("installed skill pack receipt identity %s@%s (%s) does not match lock %s@%s (%s)", receipt.Name, receipt.Version, receipt.Digest, expected.Name, expected.Version, expected.TreeDigest)
	}
	if len(receipt.Files) == 0 || len(receipt.Files) > MaxSkillTreeFiles {
		return Receipt{}, fmt.Errorf("installed skill pack receipt file count %d exceeds limit %d", len(receipt.Files), MaxSkillTreeFiles)
	}
	pending, err := receiptEntries(receipt)
	if err != nil {
		return Receipt{}, err
	}
	if err := verifySkillFilesStreamed(canonical, pending); err != nil {
		return Receipt{}, err
	}
	if len(pending) != 0 {
		return Receipt{}, errors.New("installed skill pack is missing recorded files")
	}
	return receipt, nil
}

func verifyInstalledSkillManifest(canonical string, expected release.SkillPackLock, receipt Receipt) (SkillManifest, error) {
	manifestData, err := readRegularFileBounded(filepath.Join(canonical, SkillManifestFilename), MaxSkillReceiptBytes)
	if err != nil {
		return SkillManifest{}, fmt.Errorf("read installed %s: %w", SkillManifestFilename, err)
	}
	manifest, err := ParseSkillManifest(manifestData, filepath.Join(canonical, SkillManifestFilename))
	if err != nil {
		return SkillManifest{}, err
	}
	if manifest.Name != expected.Name || manifest.Version != expected.Version {
		return SkillManifest{}, fmt.Errorf("installed skill pack manifest %s@%s does not match lock %s@%s", manifest.Name, manifest.Version, expected.Name, expected.Version)
	}
	if err := compareSkillDescriptors(SkillDescriptors(manifest), expected.Skills, expected.Name); err != nil {
		return SkillManifest{}, err
	}
	return manifest, verifyManifestEntriesInReceipt(manifest, receipt)
}

func verifyManifestEntriesInReceipt(manifest SkillManifest, receipt Receipt) error {
	for _, skill := range manifest.Skills {
		if _, ok := findReceiptEntry(receipt.Files, skill.Entrypoint); !ok {
			return fmt.Errorf("installed skill %q entrypoint %q is not recorded in receipt", skill.ID, skill.Entrypoint)
		}
		for _, script := range skill.Scripts {
			if _, ok := findReceiptEntry(receipt.Files, script); !ok {
				return fmt.Errorf("installed skill %q script %q is not recorded in receipt", skill.ID, script)
			}
		}
	}
	return nil
}

func readSkillReceiptBounded(canonical string) (Receipt, error) {
	receiptPath := filepath.Join(canonical, ReceiptFilename)
	data, err := readRegularFileBounded(receiptPath, MaxSkillReceiptBytes)
	if err != nil {
		return Receipt{}, fmt.Errorf("read skill pack receipt: %w", err)
	}
	receipt := Receipt{}
	if err := strictjson.Decode(data, &receipt); err != nil {
		return Receipt{}, fmt.Errorf("parse skill pack receipt: %w", err)
	}
	if receipt.ReceiptVersion != 1 || !identifierPattern.MatchString(receipt.Name) || !semanticVersionPattern.MatchString(receipt.Version) || receipt.Digest != receiptDigest(receipt) {
		return Receipt{}, errors.New("skill pack receipt identity or digest is invalid")
	}
	return receipt, nil
}

func verifySkillFilesStreamed(canonical string, pending map[string]ReceiptEntry) error {
	var totalBytes int64
	return filepath.WalkDir(canonical, func(candidate string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if candidate == canonical {
			return nil
		}
		if entry.Type()&os.ModeSymlink != 0 {
			return fmt.Errorf("installed skill pack contains symlink %s", candidate)
		}
		if entry.IsDir() {
			return nil
		}
		relative, err := filepath.Rel(canonical, candidate)
		if err != nil {
			return err
		}
		slashed := filepath.ToSlash(relative)
		if slashed == ReceiptFilename {
			return nil
		}
		recorded, ok := pending[slashed]
		if !ok || !entry.Type().IsRegular() {
			return fmt.Errorf("installed skill pack contains unrecorded or unsafe file %s", slashed)
		}
		remaining := MaxSkillTreeBytes - totalBytes
		size, digest, err := hashRegularFileStreamed(candidate, remaining)
		if err != nil {
			return fmt.Errorf("verify installed skill pack file %s: %w", slashed, err)
		}
		totalBytes += size
		if digest != recorded.SHA256 {
			return fmt.Errorf("installed skill pack file %s does not match its receipt", slashed)
		}
		delete(pending, slashed)
		return nil
	})
}

func hashRegularFileStreamed(path string, remaining int64) (int64, string, error) {
	info, err := os.Lstat(path)
	if err != nil {
		return 0, "", err
	}
	if !info.Mode().IsRegular() || info.Mode()&os.ModeSymlink != 0 {
		return 0, "", errors.New("not a regular file")
	}
	file, err := os.Open(path)
	if err != nil {
		return 0, "", err
	}
	defer file.Close()
	hasher := sha256.New()
	written, err := io.Copy(hasher, io.LimitReader(file, remaining+1))
	if err != nil {
		return 0, "", err
	}
	if written > remaining {
		return 0, "", fmt.Errorf("exceeds %d-byte skill pack tree limit", MaxSkillTreeBytes)
	}
	return written, hex.EncodeToString(hasher.Sum(nil)), nil
}

func findReceiptEntry(entries []ReceiptEntry, path string) (ReceiptEntry, bool) {
	for _, entry := range entries {
		if entry.Path == path {
			return entry, true
		}
	}
	return ReceiptEntry{}, false
}

func (verified VerifiedSkillPack) SkillPaths(skillID string) (string, []string, bool) {
	for _, skill := range verified.Manifest.Skills {
		if skill.ID != skillID {
			continue
		}
		entrypoint := filepath.Join(verified.Root, filepath.FromSlash(skill.Entrypoint))
		scripts := make([]string, 0, len(skill.Scripts))
		for _, script := range skill.Scripts {
			scripts = append(scripts, filepath.Join(verified.Root, filepath.FromSlash(script)))
		}
		return entrypoint, scripts, true
	}
	return "", nil, false
}
