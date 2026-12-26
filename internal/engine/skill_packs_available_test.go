package engine

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/riteofstring/code-polishy/internal/pack"
	"github.com/riteofstring/code-polishy/internal/release"
	policyschema "github.com/riteofstring/code-polishy/schema"
)

func TestParseFrontmatterDescription(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "single line",
			input: "---\nname: simple\ndescription: Explain an answer in plain words.\n---\n# Simple\n",
			want:  "Explain an answer in plain words.",
		},
		{
			name:  "quoted",
			input: "---\ndescription: \"Run a scored council review.\"\n---\n",
			want:  "Run a scored council review.",
		},
		{
			name:  "folded multiline",
			input: "---\nname: builder\ndescription: >\n  Build and verify a deliverable.\n  Use for supervised builds.\n---\n",
			want:  "Build and verify a deliverable. Use for supervised builds.",
		},
		{
			name:  "missing frontmatter",
			input: "# Plain markdown\nNo frontmatter here.\n",
			want:  "",
		},
		{
			name:  "bounded length",
			input: "---\ndescription: " + strings.Repeat("a", 300) + "\n---\n",
			want:  strings.Repeat("a", maximumSkillDescriptionChars-1) + "…",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			if got := parseFrontmatterDescription(tc.input); got != tc.want {
				t.Fatalf("parseFrontmatterDescription() = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestDesignContextReturnsAvailableSkillsMenuFromVerifiedPacks(t *testing.T) {
	t.Parallel()
	zipBytes, lockEntry := buildEngineTestSkillZip(t, "test-skills", "1.0.0", map[string]string{
		"skill-pack.json": `{
  "manifestVersion": 1,
  "name": "test-skills",
  "version": "1.0.0",
  "skills": [
    {"id": "supervise", "entrypoint": "supervise/SKILL.md", "scripts": [], "canInvokeSiblingSkills": true, "supportsRoutingControl": true, "directInvocation": "supervise"},
    {"id": "simple", "entrypoint": "simple/SKILL.md", "scripts": [], "canInvokeSiblingSkills": false, "supportsRoutingControl": false, "directInvocation": "simple"},
    {"id": "builder", "entrypoint": "builder/SKILL.md", "scripts": ["builder/run.py"], "canInvokeSiblingSkills": true, "supportsRoutingControl": true, "directInvocation": "builder --no-skills"}
  ]
}`,
		"supervise/SKILL.md": "---\nname: supervise\ndescription: Keep the agent on task.\n---\n# Supervise\n",
		"simple/SKILL.md":    "---\nname: simple\ndescription: Explain an answer in plain words.\n---\n# Simple\n",
		"builder/SKILL.md":   "---\nname: builder\ndescription: Build and verify a deliverable.\n---\n# Builder\n",
		"builder/run.py":     "print('ok')\n",
	})

	configJSON := `{
  "version": 4,
  "project": {"kind": "application"},
  "modules": [{"name": "core", "paths": ["src/**"]}],
  "tests": {"ownership": [], "suites": [{"name": "core-unit", "kind": "unit", "scope": "module", "modules": ["core"], "argv": ["go", "test", "./..."]}]},
  "skills": {
    "packs": [{"name": "test-skills", "approval": {"approvedBy": "Owner", "version": "1.0.0"}}],
    "default": {"pack": "test-skills", "skill": "supervise", "phase": "verify"}
  }
}`
	repoRoot, dataRoot := newSkillPackEngineRepo(t, configJSON, []release.SkillPackLock{lockEntry})
	writeSkillTestFile(t, repoRoot, "src/app.txt", "hello\n")
	writeSkillTestFile(t, repoRoot, "docs/guide.md", "# Guide\n")

	eng, err := Open(repoRoot, enginePolicyRoot(t), "")
	if err != nil {
		t.Fatal(err)
	}
	eng.SkillPackDataRoot = dataRoot

	uninstalledDocs := mustDesignContext(t, eng, ContextRequest{Mode: "files", Files: []string{"docs/guide.md"}})
	if len(uninstalledDocs.Findings) != 0 || uninstalledDocs.RepositoryContext.Skills == nil || len(uninstalledDocs.RepositoryContext.Skills.Available) != 0 {
		t.Fatalf("uninstalled docs-only context should succeed with empty available list: %+v", uninstalledDocs)
	}

	if _, err := pack.InstallSkillPackBytes(dataRoot, repoRoot, lockEntry, zipBytes); err != nil {
		t.Fatalf("InstallSkillPackBytes: %v", err)
	}

	codeReport := mustDesignContext(t, eng, ContextRequest{Mode: "files", Files: []string{"src/app.txt"}})
	assertCodeDesignContextAvailableSkills(t, codeReport)

	docsReport := mustDesignContext(t, eng, ContextRequest{Mode: "files", Files: []string{"docs/guide.md"}})
	if docsSkills := docsReport.RepositoryContext.Skills; docsSkills == nil || len(docsSkills.Selected) != 0 || len(docsSkills.Available) != 3 {
		t.Fatalf("expected all 3 skills available on docs-only edit, got %+v", docsSkills)
	}

	codeReport.Command = "design-context"
	raw, err := json.Marshal(codeReport)
	if err != nil {
		t.Fatal(err)
	}
	validator := policyschema.NewValidator(ReportSchemaURL)
	if err := validator.Validate(raw); err != nil {
		t.Fatalf("report failed schema validation: %v", err)
	}
}

func assertCodeDesignContextAvailableSkills(t *testing.T, codeReport Report) {
	t.Helper()
	skills := codeReport.RepositoryContext.Skills
	if skills == nil || len(skills.Selected) != 1 || skills.Selected[0].Skill != "supervise" {
		t.Fatalf("expected supervise selected, got %+v", skills)
	}
	if len(skills.Available) != 2 || skills.Available[0].Skill != "builder" || skills.Available[1].Skill != "simple" {
		t.Fatalf("expected [builder, simple] available, got %+v", skills.Available)
	}
	if skills.Available[0].Description != "Build and verify a deliverable." || skills.Available[1].Description != "Explain an answer in plain words." {
		t.Fatalf("unexpected descriptions: %+v", skills.Available)
	}
	if len(skills.Available[0].ScriptPaths) != 1 || skills.Available[0].Invocation != "builder --no-skills" {
		t.Fatalf("unexpected builder metadata: %+v", skills.Available[0])
	}
}
