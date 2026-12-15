package pack

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
)

var skillDigestPattern = regexp.MustCompile(`^[0-9a-f]{64}$`)

func SkillPackDataRoot() (string, error) {
	return skillPackDataRoot(runtime.GOOS, os.Getenv, os.UserHomeDir)
}

func skillPackDataRoot(goos string, getenv func(string) string, home func() (string, error)) (string, error) {
	if goos == "windows" {
		root := getenv("LOCALAPPDATA")
		if root == "" {
			return "", errors.New("LOCALAPPDATA is unavailable")
		}
		return filepath.Join(root, "CodePolishy", "skill-packs"), nil
	}
	if root := getenv("XDG_DATA_HOME"); root != "" {
		if !filepath.IsAbs(root) {
			return "", errors.New("XDG_DATA_HOME must be absolute")
		}
		return filepath.Join(root, "code-polishy", "skill-packs"), nil
	}
	root, err := home()
	if err != nil || root == "" {
		return "", fmt.Errorf("resolve user data home: %w", err)
	}
	return filepath.Join(root, ".local", "share", "code-polishy", "skill-packs"), nil
}

func ValidateSkillPackRoot(dataRoot, repoRoot string) (string, error) {
	if dataRoot == "" {
		return "", errors.New("skill pack root must not be empty")
	}
	absolute, err := filepath.Abs(dataRoot)
	if err != nil {
		return "", fmt.Errorf("resolve skill pack root: %w", err)
	}
	resolved, err := resolvePathAllowMissingLeaf(absolute)
	if err != nil {
		return "", fmt.Errorf("resolve skill pack root: %w", err)
	}
	if err := rejectAmbientSkillDirectory(resolved, repoRoot); err != nil {
		return "", err
	}
	if info, err := os.Lstat(absolute); err == nil {
		if !info.IsDir() || info.Mode()&os.ModeSymlink != 0 {
			return "", fmt.Errorf("skill pack root must be a regular directory: %s", absolute)
		}
	} else if !errors.Is(err, os.ErrNotExist) {
		return "", fmt.Errorf("inspect skill pack root: %w", err)
	}
	return resolved, nil
}

func ValidateSkillPackIdentity(name, version, digest string) error {
	if !identifierPattern.MatchString(name) {
		return fmt.Errorf("skill pack name %q must be a lowercase identifier", name)
	}
	if !semanticVersionPattern.MatchString(version) {
		return fmt.Errorf("skill pack %q version %q must be an exact semantic version", name, version)
	}
	if !skillDigestPattern.MatchString(digest) {
		return fmt.Errorf("skill pack %q treeDigest %q must be a 64-hex SHA-256 digest", name, digest)
	}
	return nil
}

func SkillPackInstalledRoot(dataRoot, repoRoot, name, version, digest string) (string, error) {
	if err := ValidateSkillPackIdentity(name, version, digest); err != nil {
		return "", err
	}
	resolvedRoot, err := ValidateSkillPackRoot(dataRoot, repoRoot)
	if err != nil {
		return "", err
	}
	if err := checkStoreAncestors(resolvedRoot, name, version, digest); err != nil {
		return "", err
	}
	target := filepath.Join(resolvedRoot, name, version, digest)
	resolvedTarget, err := resolvePathAllowMissingLeaf(target)
	if err != nil {
		return "", fmt.Errorf("resolve skill pack target: %w", err)
	}
	if err := rejectAmbientSkillDirectory(resolvedTarget, repoRoot); err != nil {
		return "", err
	}
	return target, nil
}

func checkStoreAncestors(resolvedRoot string, segments ...string) error {
	current := resolvedRoot
	for _, segment := range segments {
		current = filepath.Join(current, segment)
		info, err := os.Lstat(current)
		if errors.Is(err, os.ErrNotExist) {
			return nil
		}
		if err != nil {
			return fmt.Errorf("inspect skill pack store path %s: %w", current, err)
		}
		if !info.IsDir() || info.Mode()&os.ModeSymlink != 0 {
			return fmt.Errorf("skill pack store ancestor is not a regular directory: %s", current)
		}
		evaluated, err := filepath.EvalSymlinks(current)
		if err != nil {
			return fmt.Errorf("resolve skill pack store path %s: %w", current, err)
		}
		if !isPathWithin(resolvedRoot, evaluated) {
			return fmt.Errorf("skill pack store ancestor escapes store root: %s", current)
		}
	}
	return nil
}

func rejectAmbientSkillDirectory(resolvedPath, repoRoot string) error {
	var forbidden []string
	if home, err := os.UserHomeDir(); err == nil && home != "" {
		if ambient, err := resolvePathAllowMissingLeaf(filepath.Join(home, ".agents", "skills")); err == nil {
			forbidden = append(forbidden, ambient)
		}
	}
	if repoRoot != "" {
		if absRepo, err := filepath.Abs(repoRoot); err == nil {
			if ambient, err := resolvePathAllowMissingLeaf(filepath.Join(absRepo, ".agents", "skills")); err == nil {
				forbidden = append(forbidden, ambient)
			}
		}
	}
	for _, blocked := range forbidden {
		if isPathWithin(blocked, resolvedPath) {
			return fmt.Errorf("path %s must not reside inside ambient skill directory %s", resolvedPath, blocked)
		}
	}
	return nil
}

func resolvePathAllowMissingLeaf(target string) (string, error) {
	cleaned := filepath.Clean(target)
	var suffix []string
	current := cleaned
	for hops := 0; hops < 40; hops++ {
		evaluated, err := filepath.EvalSymlinks(current)
		if err == nil {
			return joinResolvedSuffix(evaluated, suffix), nil
		}
		if !errors.Is(err, os.ErrNotExist) {
			return "", err
		}
		if info, lerr := os.Lstat(current); lerr == nil && info.Mode()&os.ModeSymlink != 0 {
			linkTarget, rerr := os.Readlink(current)
			if rerr != nil {
				return "", rerr
			}
			if !filepath.IsAbs(linkTarget) {
				linkTarget = filepath.Join(filepath.Dir(current), linkTarget)
			}
			current = filepath.Clean(linkTarget)
			continue
		}
		parent := filepath.Dir(current)
		if parent == current {
			return joinResolvedSuffix(cleaned, nil), nil
		}
		suffix = append(suffix, filepath.Base(current))
		current = parent
	}
	return "", fmt.Errorf("too many symlink hops resolving %s", target)
}

func joinResolvedSuffix(base string, suffix []string) string {
	parts := make([]string, 0, len(suffix)+1)
	parts = append(parts, base)
	for i := len(suffix) - 1; i >= 0; i-- {
		parts = append(parts, suffix[i])
	}
	return filepath.Join(parts...)
}

func isPathWithin(root, candidate string) bool {
	rel, err := filepath.Rel(root, candidate)
	if err != nil {
		return false
	}
	if rel == "." {
		return true
	}
	if rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return false
	}
	return !filepath.IsAbs(rel)
}

func acquireSkillStoreLock(resolvedRoot string) (func(), error) {
	if err := os.MkdirAll(resolvedRoot, 0o755); err != nil {
		return nil, fmt.Errorf("create skill pack store root: %w", err)
	}
	lockPath := filepath.Join(resolvedRoot, ".store.lock")
	if info, err := os.Lstat(lockPath); err == nil && info.Mode()&os.ModeSymlink != 0 {
		return nil, fmt.Errorf("skill pack store lock cannot be a symlink: %s", lockPath)
	}
	file, err := os.OpenFile(lockPath, os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		return nil, fmt.Errorf("open skill pack store lock: %w", err)
	}
	if err := waitForSkillStoreLock(file); err != nil {
		_ = file.Close()
		return nil, fmt.Errorf("acquire skill pack store lock: %w", err)
	}
	return func() {
		_ = file.Close()
	}, nil
}
