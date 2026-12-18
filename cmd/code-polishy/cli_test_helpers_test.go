package main

import (
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func runBehaviorReviewCLI(t *testing.T, arguments []string) (int, string, string) {
	t.Helper()
	stdoutReader, stdoutWriter, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	stderrReader, stderrWriter, err := os.Pipe()
	if err != nil {
		_ = stdoutReader.Close()
		_ = stdoutWriter.Close()
		t.Fatal(err)
	}
	previousStdout, previousStderr := os.Stdout, os.Stderr
	os.Stdout, os.Stderr = stdoutWriter, stderrWriter
	defer func() {
		os.Stdout, os.Stderr = previousStdout, previousStderr
	}()
	status := run(arguments)
	if err := stdoutWriter.Close(); err != nil {
		t.Fatal(err)
	}
	if err := stderrWriter.Close(); err != nil {
		t.Fatal(err)
	}
	stdout, err := io.ReadAll(stdoutReader)
	if err != nil {
		t.Fatal(err)
	}
	stderr, err := io.ReadAll(stderrReader)
	if err != nil {
		t.Fatal(err)
	}
	if err := stdoutReader.Close(); err != nil {
		t.Fatal(err)
	}
	if err := stderrReader.Close(); err != nil {
		t.Fatal(err)
	}
	return status, string(stdout), string(stderr)
}

func newBehaviorReviewCLIRepository(t *testing.T) (string, string) {
	t.Helper()
	root, intent := newBehaviorReviewCLIBaseRepository(t)
	commitBehaviorReviewCLICandidate(t, root)
	return root, intent
}

func newBehaviorReviewCLIBaseRepository(t *testing.T) (string, string) {
	t.Helper()
	root := t.TempDir()
	writeBehaviorReviewCLIFile(t, root, ".code-polishy.json", `{
  "version": 4,
  "project": {"kind": "application", "capabilities": []},
  "scope": {},
  "quality": {},
  "verification": {},
  "portability": {},
  "modules": [{"name": "application", "paths": ["**"]}],
  "checks": [
    {"name": "build", "provides": ["build"], "modules": ["application"], "argv": ["true"], "runOn": ["build"]},
    {"name": "monitor", "provides": ["security-monitoring"], "argv": ["true"], "runOn": ["security"]}
  ],
  "tests": {"ownership": [], "suites": [{
    "name": "regression", "kind": "unit", "scope": "module", "modules": ["application"],
    "cost": "quick", "paths": ["evidence_test.go"], "argv": ["go", "test", "./..."], "runOn": ["focused", "recommended", "full"]
  }, {
    "name": "full", "kind": "integration", "scope": "repository",
    "argv": ["go", "test", "./..."], "runOn": ["full"]
  }]},
  "supplyChain": {},
  "exceptions": []
}`+"\n")
	writeBehaviorReviewCLIFile(t, root, "go.mod", "module example.test/behavior-review-cli\n\ngo 1.26.0\n")
	writeBehaviorReviewCLIFile(t, root, "value.go", "package behaviorreviewcli\n\nfunc Value() string { return \"old\" }\n")
	writeBehaviorReviewCLICanonicalGuidance(t, root)
	gitBehaviorReviewCLI(t, root, "init", "-b", "main")
	gitBehaviorReviewCLI(t, root, "config", "user.email", "tests@example.invalid")
	gitBehaviorReviewCLI(t, root, "config", "user.name", "Code Polishy Tests")
	gitBehaviorReviewCLI(t, root, "add", ".")
	gitBehaviorReviewCLI(t, root, "commit", "-m", "base")
	gitBehaviorReviewCLI(t, root, "switch", "-c", "feature")
	intent := writeBehaviorReviewCLIFile(t, t.TempDir(), "intent.md", "Change Value to return new.\n")
	return root, intent
}

func writeBehaviorReviewCLICanonicalGuidance(t *testing.T, root string) {
	t.Helper()
	policyRoot := behaviorReviewCLIPolicyRoot(t)
	for _, name := range []string{"AGENTS.md", "code-polishyw", "code-polishyw.ps1"} {
		contents, err := os.ReadFile(filepath.Join(policyRoot, "templates", name))
		if err != nil {
			t.Fatal(err)
		}
		writeBehaviorReviewCLIFile(t, root, name, string(contents))
		if name == "code-polishyw" || name == "code-polishyw.ps1" {
			mode := os.FileMode(0o644)
			if name == "code-polishyw" {
				mode = 0o755
			}
			if err := os.Chmod(filepath.Join(root, name), mode); err != nil {
				t.Fatal(err)
			}
		}
	}
	writeBehaviorReviewCLIFile(t, root, ".gitignore", "/.code-polishy-reports/\n/.code-polishy-artifacts/\n")
}

func commitBehaviorReviewCLICandidate(t *testing.T, root string) {
	t.Helper()
	writeBehaviorReviewCLIFile(t, root, "value.go", "package behaviorreviewcli\n\nfunc Value() string { return \"new\" }\n")
	writeBehaviorReviewCLIFile(t, root, "evidence_test.go", "package behaviorreviewcli\n\nimport \"testing\"\n\nfunc TestValue(t *testing.T) {\n\tif Value() != \"new\" {\n\t\tt.Fatalf(\"Value() = %q\", Value())\n\t}\n}\n")
	declareBehaviorReviewCLITestOwnership(t, root)
	gitBehaviorReviewCLI(t, root, "add", "value.go", "evidence_test.go", ".code-polishy.json")
	gitBehaviorReviewCLI(t, root, "commit", "-m", "candidate")
}

func declareBehaviorReviewCLITestOwnership(t *testing.T, root string) {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(root, ".code-polishy.json"))
	if err != nil {
		t.Fatal(err)
	}
	configured := strings.Replace(string(data), `"ownership": []`, `"ownership": [{"paths":["evidence_test.go"],"module":"application","focusedSuite":"regression"}]`, 1)
	writeBehaviorReviewCLIFile(t, root, ".code-polishy.json", configured)
}

func behaviorReviewCLIPolicyRoot(t *testing.T) string {
	t.Helper()
	workingDirectory, err := os.Getwd()
	if err == nil {
		if root, found := findPolicyRoot(workingDirectory); found {
			return root
		}
	}
	goExecutable, err := exec.LookPath("go")
	if err != nil {
		t.Fatalf("resolve governed Go executable: %v", err)
	}
	policyRoot, found := findPolicyRoot(filepath.Dir(goExecutable))
	if !found {
		t.Fatalf("governed Go executable is outside a Code Polishy policy root: %s", goExecutable)
	}
	return policyRoot
}

func writeBehaviorReviewCLIFile(t *testing.T, root, name, contents string) string {
	t.Helper()
	path := filepath.Join(root, filepath.FromSlash(name))
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(contents), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

func gitBehaviorReviewCLI(t *testing.T, root string, arguments ...string) {
	t.Helper()
	command := exec.Command("git", append([]string{"-C", root}, arguments...)...)
	if output, err := command.CombinedOutput(); err != nil {
		t.Fatalf("git %v: %v\n%s", arguments, err, output)
	}
}
