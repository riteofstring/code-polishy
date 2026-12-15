package policy

import (
	"strings"
	"testing"
)

func baseSkillsTestConfig(skillsJSON string) string {
	return `{
  "version": 4,
  "project": {"kind": "application"},
  "modules": [{"name": "core", "paths": ["core/**"]}],
  "tests": {
    "paths": ["core/*_test.go"],
    "ownership": [{"paths": ["core/*_test.go"], "module": "core", "focusedSuite": "unit"}],
    "suites": [{"name": "unit", "kind": "unit", "scope": "module", "modules": ["core"], "paths": ["core/*_test.go"], "argv": ["go", "test", "./..."]}]
  },
  "skills": ` + skillsJSON + `
}`
}

func TestSkillsPolicyAcceptsValidDeclineAndPhasedRules(t *testing.T) {
	t.Parallel()
	declined, err := Parse([]byte(baseSkillsTestConfig(`{"packs": []}`)), "declined.json")
	if err != nil || declined.Skills == nil || len(declined.Skills.Packs) != 0 {
		t.Fatalf("declined skills failed: %+v err=%v", declined.Skills, err)
	}

	valid, err := Parse([]byte(baseSkillsTestConfig(`{
    "packs": [{"name": "riteofstring-skills", "approval": {"approvedBy": "owner", "version": "1.2.0"}}],
    "default": {"pack": "riteofstring-skills", "skill": "supervise"},
    "rules": [
      {"name": "aim-high", "pack": "riteofstring-skills", "skill": "ambition", "phase": "intake", "when": {"modules": ["core"]}},
      {"name": "verify-core", "pack": "riteofstring-skills", "skill": "council", "phase": "verify", "when": {"paths": ["core/**"]}}
    ]
  }`)), "valid.json")
	if err != nil {
		t.Fatalf("valid skills failed: %v", err)
	}
	if valid.Skills.Default.Phase != SkillPhaseWork {
		t.Fatalf("default phase = %q, want %q", valid.Skills.Default.Phase, SkillPhaseWork)
	}
	if valid.Skills.Rules[0].Phase != SkillPhaseIntake || valid.Skills.Rules[1].Phase != SkillPhaseVerify {
		t.Fatalf("unexpected rule phases: %+v", valid.Skills.Rules)
	}
}

func TestSkillsPolicyAllowsMissingApprovalAtParseTimeAndRejectsInvalidRules(t *testing.T) {
	t.Parallel()
	if _, err := Parse([]byte(baseSkillsTestConfig(`{"packs": [{"name": "riteofstring-skills"}]}`)), "unapproved.json"); err != nil {
		t.Fatalf("missing approval must be allowed at parse time for post-load findings, got: %v", err)
	}

	for name, snippet := range map[string]string{
		"reserved default rule": `{"packs": [{"name": "p"}], "rules": [{"name": "default", "pack": "p", "skill": "s", "when": {"modules": ["core"]}}]}`,
		"unknown module":        `{"packs": [{"name": "p"}], "rules": [{"name": "r", "pack": "p", "skill": "s", "when": {"modules": ["missing"]}}]}`,
		"undeclared pack":       `{"packs": [], "default": {"pack": "p", "skill": "s"}}`,
		"empty when":            `{"packs": [{"name": "p"}], "rules": [{"name": "r", "pack": "p", "skill": "s", "when": {}}]}`,
		"bad phase":             `{"packs": [{"name": "p"}], "default": {"pack": "p", "skill": "s", "phase": "after"}}`,
	} {
		t.Run(name, func(t *testing.T) {
			if _, err := Parse([]byte(baseSkillsTestConfig(snippet)), name+".json"); err == nil {
				t.Fatalf("expected error for %s", name)
			} else if strings.TrimSpace(err.Error()) == "" {
				t.Fatalf("empty error for %s", name)
			}
		})
	}
}
