package architecturereview

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func writeBehaviorFile(t *testing.T, root, name, contents string) string {
	t.Helper()
	return writeBehaviorBytes(t, root, name, []byte(contents))
}

func writeBehaviorBytes(t *testing.T, root, name string, contents []byte) string {
	t.Helper()
	path := filepath.Join(root, filepath.FromSlash(name))
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, contents, 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

func gitBehavior(t *testing.T, root string, arguments ...string) string {
	t.Helper()
	command := exec.Command("git", append([]string{"-C", root}, arguments...)...)
	output, err := command.CombinedOutput()
	if err != nil {
		t.Fatalf("git %s: %v\n%s", strings.Join(arguments, " "), err, output)
	}
	return string(output)
}
