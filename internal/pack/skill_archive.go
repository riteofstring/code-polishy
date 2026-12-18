package pack

import (
	"archive/zip"
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/riteofstring/code-polishy/internal/release"
)

const (
	MaxSkillTreeBytes    int64 = 64 << 20
	MaxSkillTreeFiles          = 500
	MaxSkillReceiptBytes int64 = 1 << 20
)

func skillPackHTTPClient() *http.Client {
	transport := http.DefaultTransport.(*http.Transport).Clone()
	transport.ResponseHeaderTimeout = time.Minute
	return &http.Client{
		Transport: transport,
		CheckRedirect: func(request *http.Request, via []*http.Request) error {
			if len(via) >= 10 {
				return errors.New("skill pack download stopped after 10 redirects")
			}
			if request.URL == nil || request.URL.Scheme != "https" || request.URL.Host == "" || request.URL.User != nil || request.URL.Fragment != "" {
				return errors.New("skill pack redirect must stay on an HTTPS URL without credentials or fragments")
			}
			return nil
		},
	}
}

func DownloadSkillArchive(ctx context.Context, client *http.Client, rawURL, expectedSHA256 string, expectedSize int64) ([]byte, int64, error) {
	if err := validateDownloadInputs(rawURL, expectedSHA256, expectedSize); err != nil {
		return nil, 0, err
	}
	if client == nil {
		client = skillPackHTTPClient()
	}
	data, err := fetchArchiveBytes(ctx, client, rawURL, expectedSize)
	if err != nil {
		return nil, 0, err
	}
	return verifyArchiveBytes(data, expectedSHA256, expectedSize)
}

func validateDownloadInputs(rawURL, expectedSHA256 string, expectedSize int64) error {
	if _, err := release.ValidateSkillPackHTTPSURL(rawURL); err != nil {
		return fmt.Errorf("skill pack archive URL: %w", err)
	}
	if !skillDigestPattern.MatchString(expectedSHA256) {
		return errors.New("skill pack archive requires an exact 64-hex SHA-256 digest")
	}
	if expectedSize < 0 || expectedSize > release.MaxSkillArchiveBytes {
		return fmt.Errorf("skill pack archive size %d exceeds %d-byte limit", expectedSize, release.MaxSkillArchiveBytes)
	}
	return nil
}

func fetchArchiveBytes(ctx context.Context, client *http.Client, rawURL string, expectedSize int64) ([]byte, error) {
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		return nil, fmt.Errorf("create skill pack download request: %w", err)
	}
	response, err := client.Do(request)
	if err != nil {
		return nil, fmt.Errorf("download skill pack archive: %w", err)
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("download skill pack archive: unexpected HTTP status %d", response.StatusCode)
	}
	limit := int64(release.MaxSkillArchiveBytes)
	if expectedSize > 0 {
		limit = expectedSize
	}
	data, err := io.ReadAll(io.LimitReader(response.Body, limit+1))
	if err != nil {
		return nil, fmt.Errorf("read skill pack archive: %w", err)
	}
	return data, nil
}

func verifyArchiveBytes(data []byte, expectedSHA256 string, expectedSize int64) ([]byte, int64, error) {
	if int64(len(data)) > int64(release.MaxSkillArchiveBytes) {
		return nil, 0, fmt.Errorf("skill pack archive exceeds %d-byte limit", release.MaxSkillArchiveBytes)
	}
	if expectedSize > 0 && int64(len(data)) != expectedSize {
		return nil, 0, fmt.Errorf("skill pack archive size mismatch: got %d bytes, want %d", len(data), expectedSize)
	}
	sum := sha256.Sum256(data)
	actual := hex.EncodeToString(sum[:])
	if actual != expectedSHA256 {
		return nil, 0, fmt.Errorf("skill pack archive sha256 mismatch: got %s, want %s", actual, expectedSHA256)
	}
	return data, int64(len(data)), nil
}

func ExtractSkillZip(archiveBytes []byte) ([]sourceFile, error) {
	if int64(len(archiveBytes)) == 0 || int64(len(archiveBytes)) > int64(release.MaxSkillArchiveBytes) {
		return nil, fmt.Errorf("skill pack archive size must be 1..%d bytes", release.MaxSkillArchiveBytes)
	}
	reader, err := zip.NewReader(bytes.NewReader(archiveBytes), int64(len(archiveBytes)))
	if err != nil {
		return nil, fmt.Errorf("open skill pack zip: %w", err)
	}
	files := make([]sourceFile, 0, min(len(reader.File), MaxSkillTreeFiles))
	seen := map[string]bool{}
	var totalBytes int64
	for _, member := range reader.File {
		file, skip, err := extractZipMember(member, seen, len(files), MaxSkillTreeBytes-totalBytes)
		if err != nil {
			return nil, err
		}
		if skip {
			continue
		}
		seen[file.Path] = true
		totalBytes += int64(len(file.Data))
		files = append(files, file)
	}
	if err := rejectCaseCollisions(files); err != nil {
		return nil, err
	}
	sort.Slice(files, func(i, j int) bool { return files[i].Path < files[j].Path })
	return files, nil
}

func extractZipMember(member *zip.File, seen map[string]bool, currentCount int, remaining int64) (sourceFile, bool, error) {
	if strings.Contains(member.Name, "\\") {
		return sourceFile{}, false, fmt.Errorf("skill pack archive path %q contains backslash", member.Name)
	}
	mode := member.Mode()
	if mode&os.ModeSymlink != 0 {
		return sourceFile{}, false, fmt.Errorf("skill pack archive contains symlink %q", member.Name)
	}
	if member.FileInfo().IsDir() {
		return sourceFile{}, true, validateZipDirectoryName(member.Name)
	}
	if err := validateZipRegularMember(member.Name, mode, seen, currentCount); err != nil {
		return sourceFile{}, false, err
	}
	entryData, err := readZipMemberBounded(member, remaining)
	if err != nil {
		return sourceFile{}, false, err
	}
	return sourceFile{Path: member.Name, Data: entryData}, false, nil
}

func validateZipDirectoryName(name string) error {
	trimmed := strings.TrimSuffix(name, "/")
	if trimmed == "" {
		return nil
	}
	if err := exactRelativePath(trimmed); err != nil {
		return fmt.Errorf("skill pack archive directory %q: %w", name, err)
	}
	return nil
}

func validateZipRegularMember(name string, mode fs.FileMode, seen map[string]bool, currentCount int) error {
	if mode != 0 && !mode.IsRegular() {
		return fmt.Errorf("skill pack archive contains non-regular entry %q", name)
	}
	if err := exactRelativePath(name); err != nil {
		return fmt.Errorf("skill pack archive member %q: %w", name, err)
	}
	if name == ReceiptFilename {
		return fmt.Errorf("skill pack archive must not contain %s", ReceiptFilename)
	}
	if seen[name] {
		return fmt.Errorf("skill pack archive contains duplicate path %q", name)
	}
	if currentCount+1 > MaxSkillTreeFiles {
		return fmt.Errorf("skill pack exceeds %d-file limit", MaxSkillTreeFiles)
	}
	return nil
}

func readZipMemberBounded(member *zip.File, remaining int64) ([]byte, error) {
	stream, err := member.Open()
	if err != nil {
		return nil, fmt.Errorf("open skill pack archive member %q: %w", member.Name, err)
	}
	defer stream.Close()
	data, err := io.ReadAll(io.LimitReader(stream, remaining+1))
	if err != nil {
		return nil, fmt.Errorf("read skill pack archive member %q: %w", member.Name, err)
	}
	if int64(len(data)) > remaining {
		return nil, fmt.Errorf("skill pack uncompressed content exceeds %d-byte limit at %q", MaxSkillTreeBytes, member.Name)
	}
	return data, nil
}

func ReadSkillSourceDir(source string) ([]sourceFile, error) {
	canonical, err := canonicalDirectory(source)
	if err != nil {
		return nil, err
	}
	var files []sourceFile
	var totalBytes int64
	err = filepath.WalkDir(canonical, func(candidate string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil || candidate == canonical {
			return walkErr
		}
		file, skip, err := readSkillSourceEntry(canonical, candidate, entry, len(files), MaxSkillTreeBytes-totalBytes)
		if err != nil || skip {
			return err
		}
		totalBytes += int64(len(file.Data))
		files = append(files, file)
		return nil
	})
	if err != nil {
		return nil, err
	}
	if err := rejectCaseCollisions(files); err != nil {
		return nil, err
	}
	sort.Slice(files, func(i, j int) bool { return files[i].Path < files[j].Path })
	return files, nil
}

func readSkillSourceEntry(canonical, candidate string, entry fs.DirEntry, currentCount int, remaining int64) (sourceFile, bool, error) {
	if entry.Type()&os.ModeSymlink != 0 {
		return sourceFile{}, false, fmt.Errorf("skill pack source contains symlink %s", candidate)
	}
	relative, err := filepath.Rel(canonical, candidate)
	if err != nil {
		return sourceFile{}, false, err
	}
	slashed := filepath.ToSlash(relative)
	if err := exactRelativePath(slashed); err != nil {
		return sourceFile{}, false, fmt.Errorf("skill pack source path %q: %w", slashed, err)
	}
	if entry.IsDir() {
		return sourceFile{}, true, nil
	}
	if !entry.Type().IsRegular() {
		return sourceFile{}, false, fmt.Errorf("skill pack source contains non-regular file %s", slashed)
	}
	if slashed == ReceiptFilename {
		return sourceFile{}, false, fmt.Errorf("skill pack source must not contain %s", ReceiptFilename)
	}
	if currentCount+1 > MaxSkillTreeFiles {
		return sourceFile{}, false, fmt.Errorf("skill pack exceeds %d-file limit", MaxSkillTreeFiles)
	}
	data, err := readRegularFileBounded(candidate, remaining)
	if err != nil {
		return sourceFile{}, false, err
	}
	return sourceFile{Path: slashed, Data: data}, false, nil
}

func readRegularFileBounded(path string, maxBytes int64) ([]byte, error) {
	info, err := os.Lstat(path)
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() || info.Mode()&os.ModeSymlink != 0 {
		return nil, fmt.Errorf("path is not a regular file: %s", path)
	}
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	data, err := io.ReadAll(io.LimitReader(file, maxBytes+1))
	if err != nil {
		return nil, err
	}
	if int64(len(data)) > maxBytes {
		return nil, fmt.Errorf("file %s exceeds %d-byte limit", path, maxBytes)
	}
	return data, nil
}
