package engine

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	agentpolicy "github.com/riteofstring/code-polishy/internal/agents"
)

func enginePolicyRoot(t *testing.T) string {
	t.Helper()
	workingDirectory, err := os.Getwd()
	if err == nil {
		current := workingDirectory
		for {
			version, versionErr := os.Stat(filepath.Join(current, "VERSION"))
			schema, schemaErr := os.Stat(filepath.Join(current, "schema", "code-polishy.schema.json"))
			if versionErr == nil && schemaErr == nil && version.Mode().IsRegular() && schema.Mode().IsRegular() {
				return current
			}
			parent := filepath.Dir(current)
			if parent == current {
				break
			}
			current = parent
		}
	}
	goExecutable, err := exec.LookPath("go")
	if err != nil {
		t.Fatalf("resolve governed Go executable: %v", err)
	}
	current := filepath.Dir(goExecutable)
	for {
		version, versionErr := os.Stat(filepath.Join(current, "VERSION"))
		schema, schemaErr := os.Stat(filepath.Join(current, "schema", "code-polishy.schema.json"))
		if versionErr == nil && schemaErr == nil && version.Mode().IsRegular() && schema.Mode().IsRegular() {
			return current
		}
		parent := filepath.Dir(current)
		if parent == current {
			t.Fatalf("governed Go executable is outside a Code Polishy policy root: %s", goExecutable)
		}
		current = parent
	}
}

func gitBehaviorReview(t *testing.T, root string, arguments ...string) {
	t.Helper()
	command := exec.Command("git", append([]string{"-C", root}, arguments...)...)
	if output, err := command.CombinedOutput(); err != nil {
		t.Fatalf("git %v: %v\n%s", arguments, err, output)
	}
}

func installBehaviorReviewTestGuidance(t *testing.T, root string) {
	t.Helper()
	if _, err := agentpolicy.Install(root, enginePolicyRoot(t)); err != nil {
		t.Fatal(err)
	}
}
