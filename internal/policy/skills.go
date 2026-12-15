package policy

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/riteofstring/code-polishy/internal/strictjson"
	"github.com/riteofstring/code-polishy/schema"
)

const (
	SkillPhaseIntake       = "intake"
	SkillPhaseWork         = "work"
	SkillPhaseVerify       = "verify"
	SkillRoutingDirectOnly = "direct-only"
	MaxSkillPacks          = 16
	MaxSkillRules          = 64
)

var skillSemverPattern = regexp.MustCompile(`^(?:0|[1-9][0-9]*)\.(?:0|[1-9][0-9]*)\.(?:0|[1-9][0-9]*)(?:-[0-9A-Za-z.-]+)?(?:\+[0-9A-Za-z.-]+)?$`)

type SkillsPolicy struct {
	Packs   []SkillPackPolicy   `json:"packs"`
	Default *SkillDefaultPolicy `json:"default,omitempty"`
	Rules   []SkillRulePolicy   `json:"rules,omitempty"`
}

type SkillPackPolicy struct {
	Name     string             `json:"name"`
	Approval *SkillPackApproval `json:"approval,omitempty"`
}

type SkillPackApproval struct {
	ApprovedBy string `json:"approvedBy"`
	Version    string `json:"version"`
}

type SkillDefaultPolicy struct {
	Pack  string `json:"pack"`
	Skill string `json:"skill"`
	Phase string `json:"phase,omitempty"`
}

type SkillRulePolicy struct {
	Name              string        `json:"name"`
	Pack              string        `json:"pack"`
	Skill             string        `json:"skill"`
	Phase             string        `json:"phase,omitempty"`
	SupersedesDefault bool          `json:"supersedesDefault,omitempty"`
	When              SkillRuleWhen `json:"when"`
}

type SkillRuleWhen struct {
	Modules []string `json:"modules,omitempty"`
	Paths   []string `json:"paths,omitempty"`
}

func skillDefaults(skills *SkillsPolicy) {
	if skills == nil {
		return
	}
	if skills.Default != nil {
		defaultString(&skills.Default.Phase, SkillPhaseWork)
	}
	for index := range skills.Rules {
		defaultString(&skills.Rules[index].Phase, SkillPhaseWork)
	}
}

func SkillPhaseOrder(phase string) int {
	switch phase {
	case SkillPhaseIntake:
		return 0
	case SkillPhaseVerify:
		return 2
	default:
		return 1
	}
}

func validateSkills(config *Config) error {
	if config.Skills == nil {
		return nil
	}
	skills := config.Skills
	declaredPacks, err := validateSkillPackPolicies(skills.Packs)
	if err != nil {
		return err
	}
	if len(skills.Packs) == 0 {
		if skills.Default != nil || len(skills.Rules) > 0 {
			return errors.New("skills.default and skills.rules require at least one declared pack in skills.packs")
		}
		return nil
	}
	if skills.Default != nil {
		if err := validateSkillTarget("skills.default", skills.Default.Pack, skills.Default.Skill, skills.Default.Phase, declaredPacks); err != nil {
			return err
		}
	}
	return validateSkillRules(config, skills.Rules, declaredPacks)
}

func validateSkillPackPolicies(packs []SkillPackPolicy) (map[string]bool, error) {
	if len(packs) > MaxSkillPacks {
		return nil, fmt.Errorf("skills.packs declares %d entries; maximum is %d", len(packs), MaxSkillPacks)
	}
	declared := map[string]bool{}
	for index, entry := range packs {
		if err := validateSkillPackPolicyEntry(index, entry, declared); err != nil {
			return nil, err
		}
		declared[entry.Name] = true
	}
	return declared, nil
}

func validateSkillPackPolicyEntry(index int, entry SkillPackPolicy, declared map[string]bool) error {
	if !identifierPattern.MatchString(entry.Name) {
		return fmt.Errorf("skills.packs[%d].name %q must be a lowercase identifier", index, entry.Name)
	}
	if declared[entry.Name] {
		return fmt.Errorf("skills.packs declares duplicate pack %q", entry.Name)
	}
	if entry.Approval == nil {
		return nil
	}
	if strings.TrimSpace(entry.Approval.ApprovedBy) == "" {
		return fmt.Errorf("skills.packs[%d].approval.approvedBy must not be empty", index)
	}
	if !skillSemverPattern.MatchString(entry.Approval.Version) {
		return fmt.Errorf("skills.packs[%d].approval.version %q must be an exact semantic version", index, entry.Approval.Version)
	}
	return nil
}

func validateSkillRules(config *Config, rules []SkillRulePolicy, declaredPacks map[string]bool) error {
	if len(rules) > MaxSkillRules {
		return fmt.Errorf("skills.rules declares %d entries; maximum is %d", len(rules), MaxSkillRules)
	}
	seen := map[string]bool{}
	for index, rule := range rules {
		if err := validateSkillRule(config, index, rule, declaredPacks, seen); err != nil {
			return err
		}
		seen[rule.Name] = true
	}
	return nil
}

func validateSkillRule(config *Config, index int, rule SkillRulePolicy, declaredPacks, seen map[string]bool) error {
	label := fmt.Sprintf("skills.rules[%d]", index)
	if !identifierPattern.MatchString(rule.Name) {
		return fmt.Errorf("%s.name %q must be a lowercase identifier", label, rule.Name)
	}
	if rule.Name == "default" {
		return fmt.Errorf("%s.name \"default\" is reserved", label)
	}
	if seen[rule.Name] {
		return fmt.Errorf("skills.rules declares duplicate rule %q", rule.Name)
	}
	if err := validateSkillTarget(label, rule.Pack, rule.Skill, rule.Phase, declaredPacks); err != nil {
		return err
	}
	return validateSkillRuleWhen(config, label, rule.When)
}

func validateSkillRuleWhen(config *Config, label string, when SkillRuleWhen) error {
	if len(when.Modules) == 0 && len(when.Paths) == 0 {
		return fmt.Errorf("%s.when must specify modules or paths", label)
	}
	for _, module := range when.Modules {
		if _, ok := config.ModuleByName[module]; !ok {
			return fmt.Errorf("%s.when.modules references unknown module %q", label, module)
		}
	}
	for _, pattern := range when.Paths {
		if err := validateSkillPathPattern(pattern); err != nil {
			return fmt.Errorf("%s.when.paths %q: %w", label, pattern, err)
		}
	}
	return nil
}

func ValidateSkillPhase(phase string) error {
	switch phase {
	case SkillPhaseIntake, SkillPhaseWork, SkillPhaseVerify:
		return nil
	default:
		return fmt.Errorf("phase %q must be intake, work, or verify", phase)
	}
}

func validateSkillTarget(label, packName, skillID, phase string, declaredPacks map[string]bool) error {
	if !declaredPacks[packName] {
		return fmt.Errorf("%s.pack %q is not declared in skills.packs", label, packName)
	}
	if !identifierPattern.MatchString(skillID) {
		return fmt.Errorf("%s.skill %q must be a lowercase identifier", label, skillID)
	}
	if err := ValidateSkillPhase(phase); err != nil {
		return fmt.Errorf("%s.%w", label, err)
	}
	return nil
}

func validateSkillPathPattern(pattern string) error {
	if strings.TrimSpace(pattern) == "" || strings.HasPrefix(pattern, "/") || strings.Contains(pattern, "\\") {
		return errors.New("must be a non-empty relative slash-separated pattern")
	}
	if slices.Contains(strings.Split(pattern, "/"), "..") {
		return errors.New("must not contain parent traversal")
	}
	return nil
}

func ReadSkillPackApprovals(repoRoot, configPath string) ([]SkillPackPolicy, error) {
	relPath, err := relativeConfigPath(configPath)
	if err != nil {
		return nil, err
	}
	data, err := readContainedConfigBytes(repoRoot, relPath)
	if err != nil {
		return nil, err
	}
	return parseSkillPackApprovals(data, relPath)
}

func relativeConfigPath(configPath string) (string, error) {
	if configPath == "" {
		return ConfigFilename, nil
	}
	if filepath.IsAbs(configPath) {
		return "", errors.New("--config must be relative to repository root")
	}
	cleaned := filepath.Clean(configPath)
	if cleaned == ".." || strings.HasPrefix(cleaned, ".."+string(filepath.Separator)) {
		return "", fmt.Errorf("config path %q escapes repository root", configPath)
	}
	return cleaned, nil
}

func readContainedConfigBytes(repoRoot, relPath string) ([]byte, error) {
	root, err := os.OpenRoot(repoRoot)
	if err != nil {
		return nil, fmt.Errorf("open repository root: %w", err)
	}
	defer root.Close()
	info, err := root.Lstat(relPath)
	if err != nil {
		return nil, fmt.Errorf("read %s: %w", relPath, err)
	}
	if !info.Mode().IsRegular() || info.Mode()&os.ModeSymlink != 0 {
		return nil, fmt.Errorf("config path %s must be a regular file", relPath)
	}
	file, err := root.Open(relPath)
	if err != nil {
		return nil, fmt.Errorf("read %s: %w", relPath, err)
	}
	defer file.Close()
	data, err := io.ReadAll(io.LimitReader(file, maximumConfigurationBytes+1))
	if err != nil {
		return nil, fmt.Errorf("read %s: %w", relPath, err)
	}
	if len(data) == 0 || len(data) > maximumConfigurationBytes {
		return nil, fmt.Errorf("%s has an invalid byte size", relPath)
	}
	return data, nil
}

func parseSkillPackApprovals(data []byte, source string) ([]SkillPackPolicy, error) {
	if err := schema.ValidateUniqueJSON(data, 64); err != nil {
		return nil, fmt.Errorf("parse %s: %w", source, err)
	}
	var raw map[string]json.RawMessage
	if err := json.Unmarshal(data, &raw); err != nil {
		return nil, fmt.Errorf("parse %s: %w", source, err)
	}
	skillsRaw, ok := raw["skills"]
	if !ok || len(skillsRaw) == 0 || string(skillsRaw) == "null" {
		return nil, nil
	}
	var skills SkillsPolicy
	if err := strictjson.Decode(skillsRaw, &skills); err != nil {
		return nil, fmt.Errorf("parse %s skills: %w", source, err)
	}
	if _, err := validateSkillPackPolicies(skills.Packs); err != nil {
		return nil, err
	}
	return skills.Packs, nil
}
