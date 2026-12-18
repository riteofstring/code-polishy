package release

import (
	"cmp"
	"errors"
	"fmt"
	"net/url"
	"regexp"
	"slices"
	"strings"
)

const (
	MaxSkillPacks              = 16
	MaxSkillDescriptorsPerPack = 64
	MaxSkillArchiveBytes       = 16 << 20
	MaxDirectInvocationBytes   = 128
)

var (
	skillIdentifierPattern      = regexp.MustCompile(`^[a-z][a-z0-9]*(?:[.-][a-z0-9]+)*$`)
	skillSemanticVersionPattern = regexp.MustCompile(`^(?:0|[1-9][0-9]*)\.(?:0|[1-9][0-9]*)\.(?:0|[1-9][0-9]*)(?:-[0-9A-Za-z.-]+)?(?:\+[0-9A-Za-z.-]+)?$`)
	directInvocationPattern     = regexp.MustCompile(`^[a-z][a-z0-9]*(?:[.-][a-z0-9]+)*(?: [A-Za-z0-9._=/:-]+)*$`)
)

type SkillPackLock struct {
	Name       string            `json:"name"`
	Version    string            `json:"version"`
	TreeDigest string            `json:"treeDigest"`
	Archive    SkillPackArchive  `json:"archive"`
	Skills     []SkillDescriptor `json:"skills"`
}

type SkillPackArchive struct {
	URL    string `json:"url"`
	SHA256 string `json:"sha256"`
	Size   int64  `json:"size"`
}

type SkillDescriptor struct {
	ID                     string `json:"id"`
	CanInvokeSiblingSkills bool   `json:"canInvokeSiblingSkills"`
	SupportsRoutingControl bool   `json:"supportsRoutingControl"`
	DirectInvocation       string `json:"directInvocation"`
}

func ValidateDirectInvocation(skillID, invocation string) error {
	if len(invocation) == 0 || len(invocation) > MaxDirectInvocationBytes {
		return fmt.Errorf("skill %q directInvocation must be 1..%d bytes", skillID, MaxDirectInvocationBytes)
	}
	if !directInvocationPattern.MatchString(invocation) {
		return fmt.Errorf("skill %q directInvocation contains unsupported syntax", skillID)
	}
	firstToken, _, _ := strings.Cut(invocation, " ")
	if firstToken != skillID {
		return fmt.Errorf("skill %q directInvocation must start with %q", skillID, skillID)
	}
	return nil
}

func ValidateSkillPackHTTPSURL(raw string) (*url.URL, error) {
	parsed, err := parseReleaseHTTPSURL(raw)
	if err != nil {
		return nil, err
	}
	if !strings.HasSuffix(strings.ToLower(parsed.Path), ".zip") {
		return nil, errors.New("skill pack archive URL path must end with .zip")
	}
	return parsed, nil
}

func ValidateSkillPackLock(entry SkillPackLock) error {
	if err := validateSkillPackLockHeader(entry); err != nil {
		return err
	}
	return validateSkillPackLockDescriptors(entry.Name, entry.Skills)
}

func validateSkillPackLockHeader(entry SkillPackLock) error {
	if !skillIdentifierPattern.MatchString(entry.Name) {
		return fmt.Errorf("skill pack name %q must be a lowercase identifier", entry.Name)
	}
	if !skillSemanticVersionPattern.MatchString(entry.Version) {
		return fmt.Errorf("skill pack %q version %q must be an exact semantic version", entry.Name, entry.Version)
	}
	if !digestPattern.MatchString(entry.TreeDigest) {
		return fmt.Errorf("skill pack %q treeDigest must be a 64-hex SHA-256 digest", entry.Name)
	}
	if _, err := ValidateSkillPackHTTPSURL(entry.Archive.URL); err != nil {
		return fmt.Errorf("skill pack %q archive url: %w", entry.Name, err)
	}
	if !digestPattern.MatchString(entry.Archive.SHA256) {
		return fmt.Errorf("skill pack %q archive sha256 must be a 64-hex SHA-256 digest", entry.Name)
	}
	if entry.Archive.Size <= 0 || entry.Archive.Size > MaxSkillArchiveBytes {
		return fmt.Errorf("skill pack %q archive size must be 1..%d bytes", entry.Name, MaxSkillArchiveBytes)
	}
	return nil
}

func validateSkillPackLockDescriptors(packName string, skills []SkillDescriptor) error {
	if len(skills) == 0 || len(skills) > MaxSkillDescriptorsPerPack {
		return fmt.Errorf("skill pack %q must declare 1..%d skills", packName, MaxSkillDescriptorsPerPack)
	}
	seen := map[string]bool{}
	for _, skill := range skills {
		if !skillIdentifierPattern.MatchString(skill.ID) {
			return fmt.Errorf("skill pack %q skill id %q must be a lowercase identifier", packName, skill.ID)
		}
		if seen[skill.ID] {
			return fmt.Errorf("skill pack %q declares duplicate skill %q", packName, skill.ID)
		}
		seen[skill.ID] = true
		if err := ValidateDirectInvocation(skill.ID, skill.DirectInvocation); err != nil {
			return fmt.Errorf("skill pack %q: %w", packName, err)
		}
	}
	return nil
}

func ValidateSkillPacks(entries []SkillPackLock) error {
	if len(entries) > MaxSkillPacks {
		return fmt.Errorf("records %d skill packs; maximum is %d", len(entries), MaxSkillPacks)
	}
	seen := map[string]bool{}
	for _, entry := range entries {
		if err := ValidateSkillPackLock(entry); err != nil {
			return err
		}
		if seen[entry.Name] {
			return fmt.Errorf("records duplicate skill pack %q", entry.Name)
		}
		seen[entry.Name] = true
	}
	return nil
}

func CanonicalizeSkillPacks(entries []SkillPackLock) []SkillPackLock {
	if len(entries) == 0 {
		return nil
	}
	result := make([]SkillPackLock, len(entries))
	for i, entry := range entries {
		copied := entry
		copied.Skills = slices.Clone(entry.Skills)
		slices.SortFunc(copied.Skills, func(a, b SkillDescriptor) int {
			return cmp.Compare(a.ID, b.ID)
		})
		result[i] = copied
	}
	slices.SortFunc(result, func(a, b SkillPackLock) int {
		return cmp.Compare(a.Name, b.Name)
	})
	return result
}
