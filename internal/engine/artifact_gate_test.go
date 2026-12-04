package engine

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"crypto/x509"
	"encoding/json"
	"encoding/pem"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/riteofstring/code-polishy/internal/policy"
	"github.com/riteofstring/code-polishy/internal/release"
	"github.com/riteofstring/code-polishy/internal/runner"
)

func TestMergeGateDatabaseFailurePreventsTestsAndBuilds(t *testing.T) {
	for _, level := range []string{"recommended", "full"} {
		t.Run(level, func(t *testing.T) {
			engine, boundary := artifactGateEngine(t, level)
			boundary.failure = "artifact-security-docker-database-download-start"
			report, err := engine.MergeGate(t.Context(), "main")
			requireArtifactGateFailure(t, report, err, "scanner:vulnerability-database")
			if report.MergePolicy.Level != level {
				t.Fatalf("merge level = %s", report.MergePolicy.Level)
			}
			for _, command := range []string{"focused", "full", "content-build", "artifact-security-docker-scanner-inspect"} {
				if slices.Contains(boundary.commands, command) {
					t.Fatalf("database failure ran %s", command)
				}
			}
			requireArtifactGateCleanup(t, boundary)
		})
	}
}

func TestMergeGateResumeReusesTestsAfterLateArtifactFailure(t *testing.T) {
	engine, boundary := artifactGateEngine(t, "recommended")
	boundary.failure = "artifact-security-docker-scanner-inspect"
	for attempt := range 2 {
		report, err := engine.MergeGateWithOptions(t.Context(), "main", MergeGateOptions{Resume: attempt > 0})
		requireArtifactGateFailure(t, report, err, "code-polishy-scanner:self-scan")
		if countCommand(boundary.commands, "focused") != 1 || countCommand(boundary.commands, "artifact-security-docker-database-download-start") != attempt+1 {
			t.Fatalf("resume repeated tests or skipped database acquisition: %v", boundary.commands)
		}
		if attempt > 0 && !slices.Contains(report.GateRunPolicy.ReusedPhases, "focused") {
			t.Fatalf("resume omitted test evidence: %+v", report.GateRunPolicy)
		}
		requireArtifactGateCleanup(t, boundary)
	}
	download := slices.Index(boundary.commands, "artifact-security-docker-database-download-start")
	tests := slices.Index(boundary.commands, "focused")
	build := slices.Index(boundary.commands, "content-build")
	scan := slices.Index(boundary.commands, "artifact-security-docker-scanner-inspect")
	if download >= tests || tests >= build || build >= scan {
		t.Fatalf("artifact preparation and scanning crossed test/build boundaries: %v", boundary.commands)
	}
}

func TestMergeGateCleansPreparedDatabaseAfterBuildFailure(t *testing.T) {
	engine, boundary := artifactGateEngine(t, "recommended")
	boundary.failure = "content-build"
	report, err := engine.MergeGate(t.Context(), "main")
	if err != nil || !HasFindings(report) || !slices.Contains(boundary.commands, "focused") || slices.Contains(boundary.commands, "artifact-security-docker-scanner-inspect") {
		t.Fatalf("build failure = %+v %v commands=%v", report, err, boundary.commands)
	}
	requireArtifactGateCleanup(t, boundary)
}

func requireArtifactGateFailure(t *testing.T, report Report, err error, subject string) {
	t.Helper()
	if err != nil || report.GateRunPolicy == nil || report.GateRunPolicy.Status != "failed" {
		t.Fatalf("artifact gate = %+v %v", report, err)
	}
	for _, finding := range report.Findings {
		if finding.Check == "artifactSecurity.operation" && finding.Subject == subject {
			want := []string{"code-polishy", "merge-gate", "--base", "main", "--resume"}
			if finding.Remediation.NextCommand == nil || !slices.Equal(finding.Remediation.NextCommand.Argv, want) {
				t.Fatalf("artifact failure lost gate recovery: %+v", finding)
			}
			if finding.VerificationPhase != policy.VerificationSecurity {
				t.Fatalf("artifact failure lost security ownership: %+v", finding)
			}
			return
		}
	}
	t.Fatalf("missing artifact failure %s: %+v", subject, report.Findings)
}

func requireArtifactGateCleanup(t *testing.T, boundary *artifactGateBoundary) {
	t.Helper()
	if !slices.Contains(boundary.commands, "artifact-security-docker-remove-scanner") || boundary.cache == "" {
		t.Fatalf("scanner cleanup was omitted: %v", boundary.commands)
	}
	if _, err := os.Stat(filepath.Dir(boundary.cache)); !os.IsNotExist(err) {
		t.Fatalf("prepared database workspace remains: %v", err)
	}
}

func artifactGateEngine(t *testing.T, level string) (*Engine, *artifactGateBoundary) {
	t.Helper()
	root := contentRepository(t, nil)
	writeEngineFile(t, root, ".gitignore", "/.code-polishy-reports/\n/.code-polishy-artifacts/\n", 0600)
	writeArtifactGateScanner(t, root)
	writeEngineFile(t, root, "content/image.tar", "target image\n", 0600)
	initializeEngineGitRepository(t, root)
	if level == "full" {
		path := filepath.Join(root, policy.ConfigFilename)
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		writeEngineFile(t, root, policy.ConfigFilename, string(data)+"\n", 0600)
	} else {
		writeEngineFile(t, root, "content/data.json", "{\"changed\":true}\n", 0600)
	}
	commitEngineCandidate(t, root, "change content")
	engine, err := Open(root, root, "")
	if err != nil {
		t.Fatal(err)
	}
	engine.Repository.Config.SupplyChain.ArtifactSecurity = policy.ArtifactSecurity{
		Targets: []policy.ArtifactTarget{{Name: "image", Mode: "archive", Archive: "content/image.tar"}},
	}
	toolRoot := t.TempDir()
	executable := "docker"
	if runtime.GOOS == "windows" {
		executable += ".exe"
	}
	writeEngineFile(t, toolRoot, executable, "fixture", 0700)
	t.Setenv("PATH", toolRoot+string(os.PathListSeparator)+os.Getenv("PATH"))
	boundary := &artifactGateBoundary{}
	engine.Runner = boundary
	return engine, boundary
}

func writeArtifactGateScanner(t *testing.T, root string) {
	t.Helper()
	public, private, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	publicKey, err := x509.MarshalPKIXPublicKey(public)
	if err != nil {
		t.Fatal(err)
	}
	privateKey, err := x509.MarshalPKCS8PrivateKey(private)
	if err != nil {
		t.Fatal(err)
	}
	writeEngineFile(t, root, "artifact-security/publisher.pem", string(pem.EncodeToMemory(&pem.Block{Type: "PUBLIC KEY", Bytes: publicKey})), 0600)
	writeEngineFile(t, root, "artifact-security/scanner-contract.txt", "code-polishy-trivy/v1\n", 0600)
	writeEngineFile(t, root, "artifact-security/scanner.Dockerfile", "FROM scratch\n", 0600)
	manifest := release.ScannerManifest{
		Version: "1.0.0", Contract: "code-polishy-trivy/v1", TrivyVersion: "1.0.0",
		SourceImage: "docker.io/aquasec/trivy@sha256:" + strings.Repeat("a", 64), ReassessBy: time.Now().Add(time.Hour),
		Evidence: "Synthetic scanner for gate execution tests.",
		OpenVEX:  json.RawMessage(`{"@context":"https://openvex.dev/ns/v0.2.0","@id":"https://example.test/scanner","author":"Fixture","timestamp":"2000-01-01T00:00:00Z","version":1,"statements":[]}`),
	}
	data, err := json.Marshal(manifest)
	if err != nil {
		t.Fatal(err)
	}
	signed, err := release.SignScanner(data, pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: privateKey}))
	if err != nil {
		t.Fatal(err)
	}
	lock, _, err := release.ReadLock(enginePolicyRoot(t))
	if err != nil {
		t.Fatal(err)
	}
	lock.Scanner = &signed
	if err := release.WriteLock(root, lock); err != nil {
		t.Fatal(err)
	}
}

type artifactGateBoundary struct {
	commands []string
	failure  string
	cache    string
}

func (boundary *artifactGateBoundary) Execute(_ context.Context, invocation runner.Invocation) (runner.Result, runner.Output, error) {
	command := invocation.Command
	boundary.commands = append(boundary.commands, command.Name)
	if command.Name == boundary.failure {
		return runner.Result{ExitStatus: 1, FailureCategory: runner.FailureCommandExit}, runner.Output{}, errors.New("context deadline exceeded")
	}
	output := runner.Output{}
	switch command.Name {
	case "artifact-security-docker-endpoint":
		output.Stdout = []byte("unix:///run/user/1000/docker.sock\n")
	case "artifact-security-docker-platform":
		output.Stdout = []byte("amd64 [\"name=rootless\"]\n")
	case "artifact-security-docker-verify-source":
		output.Stdout = []byte(`["` + command.Argv[len(command.Argv)-1] + `"]`)
	case "artifact-security-docker-scanner-version-start":
		output.Stdout = []byte("Version: 1.0.0\n")
	case "artifact-security-docker-database-download-create":
		for _, argument := range command.Argv {
			if strings.HasPrefix(argument, "type=bind,src=") {
				boundary.cache = strings.TrimSuffix(strings.TrimPrefix(argument, "type=bind,src="), ",dst=/cache")
			}
		}
	case "artifact-security-docker-database-download-start":
		if err := boundary.writeDatabase(); err != nil {
			return runner.Result{}, output, err
		}
	}
	return runner.Result{}, output, nil
}

func (boundary *artifactGateBoundary) writeDatabase() error {
	directory := filepath.Join(boundary.cache, "db")
	if err := os.MkdirAll(directory, 0700); err != nil {
		return err
	}
	now := time.Now().UTC()
	data, err := json.Marshal(map[string]any{"Version": 2, "UpdatedAt": now, "DownloadedAt": now, "NextUpdate": now.Add(time.Hour)})
	if err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(directory, "metadata.json"), data, 0600); err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(directory, "trivy.db"), []byte("database"), 0600)
}
