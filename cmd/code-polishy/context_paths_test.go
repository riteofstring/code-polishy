package main

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/riteofstring/code-polishy/internal/engine"
	"github.com/riteofstring/code-polishy/internal/policy"
)

func TestDesignContextPreservesDirtyFilesAndPlannedPaths(t *testing.T) {
	root, policyRoot := newDesignContextCLIRepository(t)
	writeBehaviorReviewCLIFile(t, root, "value.go", "package application\nconst Staged = 1\n")
	gitBehaviorReviewCLI(t, root, "add", "value.go")
	writeBehaviorReviewCLIFile(t, root, "value.go", "package application\nconst Pending = 2\n")
	staged := contextGitOutput(t, root, "diff", "--cached")
	unstaged := contextGitOutput(t, root, "diff")
	before := contextGitOutput(t, root, "status", "--porcelain")
	arguments := []string{"--repo-root", root, "--policy-root", policyRoot, "design-context", "--files", "value.go", "--new-path", "retrospective/README.md", "--format", "json"}
	status, stdout, stderr := captureRunOutput(t, arguments)
	var report engine.Report
	if err := json.Unmarshal([]byte(stdout), &report); err != nil || status != 0 || stderr != "" || report.RepositoryContext == nil {
		t.Fatalf("dirty context: status=%d report=%+v error=%v stderr=%q", status, report, err, stderr)
	}
	if report.RequestedSelection == nil || !slices.Equal(report.RequestedSelection.Planned, []string{"retrospective/README.md"}) || !slices.Equal(report.RequestedSelection.Expanded, []string{"value.go"}) || before != contextGitOutput(t, root, "status", "--porcelain") {
		t.Fatalf("planned paths or dirty files changed: %+v", report.RequestedSelection)
	}
	if staged != contextGitOutput(t, root, "diff", "--cached") || unstaged != contextGitOutput(t, root, "diff") {
		t.Fatal("context altered staged or unstaged contents")
	}
	for _, path := range []string{"retrospective", "procedure-must-not-run", "executed-check"} {
		if _, err := os.Stat(filepath.Join(root, path)); !os.IsNotExist(err) {
			t.Fatalf("context created %s: %v", path, err)
		}
	}
}

func contextGitOutput(t *testing.T, root string, arguments ...string) string {
	t.Helper()
	command := exec.Command("git", append([]string{"-C", root}, arguments...)...)
	output, err := command.Output()
	if err != nil {
		t.Fatal(err)
	}
	return string(output)
}

func TestDesignContextAcceptsOnlyPlannedPaths(t *testing.T) {
	root, policyRoot := newDesignContextCLIRepository(t)
	status, stdout, stderr := captureRunOutput(t, []string{"--repo-root", root, "--policy-root", policyRoot, "design-context", "--new-path", "retrospective/README.md", "--format", "json"})
	if status != 0 || stderr != "" || !strings.Contains(stdout, `"planned"`) || !strings.Contains(stdout, "retrospective/README.md") {
		t.Fatalf("context: status=%d stdout=%q stderr=%q", status, stdout, stderr)
	}
}

func TestDesignContextHandlesEmptyModulesWithoutSideEffects(t *testing.T) {
	root, policyRoot := newDesignContextCLIRepository(t)
	data, err := os.ReadFile(filepath.Join(root, policy.ConfigFilename))
	if err != nil {
		t.Fatal(err)
	}
	var config map[string]any
	if err := json.Unmarshal(data, &config); err != nil {
		t.Fatal(err)
	}
	config["modules"] = append(config["modules"].([]any),
		policy.Module{Name: "payments", Paths: []string{"payments/**"}},
		policy.Module{Name: "checkout", Paths: []string{"checkout/**"}, DependsOn: []string{"payments"}},
		policy.Module{Name: "storefront", Paths: []string{"storefront/**"}, DependsOn: []string{"checkout"}},
		policy.Module{Name: "catalog", Paths: []string{"catalog/**"}},
	)
	data, err = json.Marshal(config)
	if err != nil {
		t.Fatal(err)
	}
	writeBehaviorReviewCLIFile(t, root, policy.ConfigFilename, string(data))
	gitBehaviorReviewCLI(t, root, "add", policy.ConfigFilename)
	gitBehaviorReviewCLI(t, root, "commit", "-m", "Declare empty modules")
	common := []string{"--repo-root", root, "--policy-root", policyRoot}
	for _, module := range []string{"payments", "checkout", "storefront", "catalog"} {
		t.Run(module, func(t *testing.T) {
			status, stdout, stderr := captureRunOutput(t, append(slices.Clone(common), "design-context", "--module", module, "--format", "json"))
			var report engine.Report
			if err := json.Unmarshal([]byte(stdout), &report); err != nil || status != 0 || stderr != "" || report.RepositoryContext == nil || report.RequestedSelection == nil {
				t.Fatalf("module context: status=%d report=%+v error=%v stderr=%q", status, report, err, stderr)
			}
			if len(report.RequestedSelection.Expanded) != 0 {
				t.Fatalf("empty module selection = %+v", report.RequestedSelection)
			}
			assertCapabilityCLIDidNotExecute(t, root)
			if status := contextGitOutput(t, root, "status", "--porcelain"); status != "" {
				t.Fatalf("context dirtied checkout: %s", status)
			}
		})
	}
}
