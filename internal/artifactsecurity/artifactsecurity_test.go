package artifactsecurity

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/riteofstring/code-polishy/internal/policy"
	"github.com/riteofstring/code-polishy/internal/repository"
	"github.com/riteofstring/code-polishy/internal/runner"
)

func TestParseTrivyReportNormalizesFindingsWithoutSecretContent(t *testing.T) {
	t.Parallel()
	imageID := "sha256:" + strings.Repeat("a", 64)
	payload := []byte(`{
  "SchemaVersion": 2,
  "Trivy": {"Version":"0.72.0"},
  "ArtifactType":"container_image",
  "Metadata":{"ImageID":"` + imageID + `","OS":{"Family":"alpine","Name":"3.18","EOSL":true}},
  "Results":[{
    "Target":"app",
    "Vulnerabilities":[{"VulnerabilityID":"CVE-2026-1000","PkgName":"example","PkgIdentifier":{"PURL":"pkg:apk/alpine/example@1.2.3"},"InstalledVersion":"1.2.3","FixedVersion":"1.2.4","Severity":"HIGH","Title":"unsafe path"}],
    "Secrets":[{"RuleID":"private-key","Category":"key","Severity":"CRITICAL","Title":"private key","StartLine":2,"EndLine":4,"Match":"SUPER-SECRET"}],
    "Misconfigurations":[{"ID":"DS001","Title":"root user","Severity":"HIGH","Status":"FAIL"}]
  }]
}`)
	findings, gotImageID, err := parseTrivyReport("agent", imageID, "0.72.0", payload)
	if err != nil {
		t.Fatal(err)
	}
	if gotImageID != imageID || len(findings) != 4 {
		t.Fatalf("image=%q findings=%+v", gotImageID, findings)
	}
	for _, finding := range findings {
		if strings.Contains(normalizedFindingKey(finding), "SUPER-SECRET") {
			t.Fatal("secret match leaked into normalized finding")
		}
	}
}

func TestContainerVulnerabilityIdentityNamesTheDeclaredTarget(t *testing.T) {
	t.Parallel()
	finding := normalizedFinding{Artifact: "agent", Kind: "vulnerability", ID: "CVE-2026-1000", Severity: "HIGH", Package: "example", PackagePURL: "pkg:apk/alpine/example@1.2.3", AffectedVersion: "1.2.3"}
	target := policy.ArtifactTarget{Name: "api", Mode: "dockerfile", Dockerfile: "Dockerfile"}
	if identity := (&scannerRuntime{}).policyFinding(target, preparedArtifact{mode: "dockerfile"}, finding).Vulnerability; identity.Scope != "api" {
		t.Fatalf("identity = %+v", identity)
	}
	if scanner := (&scannerRuntime{}).policyFinding(target, preparedArtifact{mode: "scanner"}, finding).Vulnerability; scanner.Scope != policy.LockFilename {
		t.Fatalf("scanner identity = %+v", scanner)
	}
}

func TestVendorBulletinSharedByTwoAdvisoriesIsNotAnIdentity(t *testing.T) {
	t.Parallel()
	imageID := "sha256:" + strings.Repeat("a", 64)
	vulnerability := func(advisory string) string {
		return `{"VulnerabilityID":"` + advisory + `","VendorIDs":["RHSA-2026:1234"],"PkgName":"openssl","PkgIdentifier":{"PURL":"pkg:rpm/redhat/openssl@3.0.7"},"InstalledVersion":"3.0.7","Severity":"HIGH"}`
	}
	payload := []byte(`{"SchemaVersion":2,"Trivy":{"Version":"0.72.0"},"ArtifactType":"container_image","Metadata":{"ImageID":"` + imageID + `"},
  "Results":[{"Target":"app","Vulnerabilities":[` + vulnerability("CVE-2026-1000") + `,` + vulnerability("CVE-2026-2000") + `]}]}`)
	normalized, _, err := parseTrivyReport("agent", imageID, "0.72.0", payload)
	if err != nil {
		t.Fatal(err)
	}
	target := policy.ArtifactTarget{Name: "api", Mode: "dockerfile", Dockerfile: "Dockerfile"}
	findings := make([]policy.Finding, 0, len(normalized))
	for _, finding := range normalized {
		findings = append(findings, (&scannerRuntime{}).policyFinding(target, preparedArtifact{mode: "dockerfile"}, finding))
	}
	now := time.Now().UTC()
	assessment := policy.VulnerabilityAssessment{
		ID: "accepted", Ecosystem: policy.ContainerEcosystem, Package: "pkg:rpm/redhat/openssl@3.0.7", AffectedVersion: "3.0.7", Scope: "api",
		Severity: "high", Status: policy.RiskAcceptedAssessment, ApprovedBy: "A Maintainer", Expires: policy.Date{Time: now.AddDate(0, 0, 7)},
	}
	for advisory, want := range map[string]int{"RHSA-2026:1234": 0, "CVE-2026-1000": 1} {
		assessment.Advisory = advisory
		_, accepted := policy.ApplyVulnerabilityAssessments(findings, []policy.VulnerabilityAssessment{assessment}, now, policy.VulnerabilityObservations{})
		if len(accepted) != want {
			t.Fatalf("assessment of %s accepted %+v, want %d finding(s)", advisory, accepted, want)
		}
	}
}

func TestParseTrivyReportRejectsNonBlockingSeverity(t *testing.T) {
	t.Parallel()
	imageID := "sha256:" + strings.Repeat("a", 64)
	payload := []byte(`{
  "SchemaVersion":1,"Trivy":{"Version":"0.72.0"},"ArtifactType":"container_image",
  "Metadata":{"ImageID":"` + imageID + `"},
  "Results":[{"Target":"app","Vulnerabilities":[{"VulnerabilityID":"CVE-2026-1000","PkgName":"example","InstalledVersion":"1.2.3","Severity":"MEDIUM"}]}]
}`)
	if _, _, err := parseTrivyReport("agent", imageID, "0.72.0", payload); err == nil {
		t.Fatal("non-blocking severity was accepted after scanner filtering")
	}
}

func TestOpenVEXReconciliationKeepsUnusedStatementsSeparate(t *testing.T) {
	t.Parallel()
	finding := normalizedFinding{
		Artifact: "agent", Kind: "vulnerability", ID: "CVE-2026-1000", Severity: "HIGH",
		Target: "app", Package: "example", PackagePURL: "pkg:apk/alpine/example@1.2.3", AffectedVersion: "1.2.3",
	}
	assessment := openVEXAssessment{
		Advisory: finding.ID, Product: finding.PackagePURL,
		Justification: "vulnerable_code_not_in_execute_path", ImpactStatement: "The affected call path is not present in this artifact.",
	}
	key := openVEXKey(assessment.Advisory, assessment.Product)
	blocking, accepted, unused, err := reconcileOpenVEX([]normalizedFinding{finding}, nil, map[string]openVEXAssessment{key: assessment})
	if err != nil || len(blocking) != 0 || len(accepted) != 1 || len(unused) != 0 {
		t.Fatalf("blocking=%+v accepted=%+v err=%v", blocking, accepted, err)
	}
	extra := assessment
	extra.Advisory = "CVE-2026-2000"
	blocking, accepted, unused, err = reconcileOpenVEX([]normalizedFinding{finding}, nil, map[string]openVEXAssessment{key: assessment, openVEXKey(extra.Advisory, extra.Product): extra})
	if err != nil || len(blocking) != 0 || len(accepted) != 1 || len(unused) != 1 || unused[0] != extra {
		t.Fatalf("unused assessment altered enforcement: %v %v %v %v", blocking, accepted, unused, err)
	}
	for _, test := range []struct {
		name               string
		observed, enforced []normalizedFinding
		assessments        map[string]openVEXAssessment
	}{
		{"unsuppressed", []normalizedFinding{finding}, []normalizedFinding{finding}, map[string]openVEXAssessment{key: assessment}},
		{"unassessed", []normalizedFinding{finding}, nil, nil},
		{"introduced", nil, []normalizedFinding{finding}, nil},
		{"non-vulnerability", []normalizedFinding{{Kind: "secret", ID: finding.ID, PackagePURL: finding.PackagePURL}}, nil, map[string]openVEXAssessment{key: assessment}},
	} {
		t.Run(test.name, func(t *testing.T) {
			if _, _, _, err := reconcileOpenVEX(test.observed, test.enforced, test.assessments); err == nil {
				t.Fatal("invalid suppression was accepted")
			}
		})
	}
}

func TestOpenVEXEmptyAssessmentsRetainBlockingFindings(t *testing.T) {
	t.Parallel()
	now := time.Now().UTC().Truncate(time.Second)
	for _, statements := range []string{`,"statements":[]`, `,"statements":null`, ""} {
		path := filepath.Join(t.TempDir(), "assessment.openvex.json")
		payload := fmt.Sprintf(`{"@context":"https://openvex.dev/ns/v0.2.0","@id":"https://example.test/vex/empty","author":"Security team","timestamp":%q,"version":1%s}`, now.Format(time.RFC3339), statements)
		if err := os.WriteFile(path, []byte(payload), 0o600); err != nil {
			t.Fatal(err)
		}
		assessments, err := parseOpenVEX(path, now)
		if statements != `,"statements":[]` {
			if err == nil {
				t.Fatalf("missing assessment array was accepted: %s", payload)
			}
			continue
		}
		if err != nil {
			t.Fatal(err)
		}
		finding := normalizedFinding{Kind: "vulnerability", ID: "CVE-2026-111943", Severity: "HIGH", PackagePURL: "pkg:golang/stdlib@v1.26.6"}
		blocking, accepted, unused, err := reconcileOpenVEX([]normalizedFinding{finding}, []normalizedFinding{finding}, assessments)
		if err != nil || len(blocking) != 1 || len(accepted) != 0 || len(unused) != 0 {
			t.Fatalf("empty policy changed findings: blocking=%+v accepted=%+v err=%v", blocking, accepted, err)
		}
	}
}

func TestParseOpenVEXRequiresBoundedExactAssessment(t *testing.T) {
	t.Parallel()
	path := filepath.Join(t.TempDir(), "assessment.openvex.json")
	now := time.Now().UTC().Truncate(time.Second)
	document := `{
  "@context":"https://openvex.dev/ns/v0.2.0",
  "@id":"https://example.test/vex/1",
  "author":"Security team",
  "timestamp":"` + now.Format(time.RFC3339) + `",
  "version":1,
  "statements":[{
    "vulnerability":{"name":"CVE-2026-1000"},
    "products":[{"@id":"pkg:apk/alpine/example@1.2.3"}],
    "status":"not_affected",
    "justification":"vulnerable_code_not_in_execute_path",
    "impact_statement":"The affected call path is not present in this artifact."
  }]
}`
	if err := os.WriteFile(path, []byte(document), 0o600); err != nil {
		t.Fatal(err)
	}
	assessments, err := parseOpenVEX(path, now)
	if err != nil || len(assessments) != 1 {
		t.Fatalf("assessments=%+v err=%v", assessments, err)
	}
}

func TestScannerMountRejectsOptionInjectionAndExternalPaths(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	state := scannerRuntime{root: root}
	insidePath := filepath.Join(root, "image.tar")
	if err := os.WriteFile(insidePath, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := state.mountArgument(scannerMount{source: insidePath + ",readonly", target: "/input/image.tar", readOnly: true}); err == nil {
		t.Fatal("Docker mount option injection was accepted")
	}
	if _, err := state.mountArgument(scannerMount{source: filepath.Join(t.TempDir(), "image.tar"), target: "/input/image.tar", readOnly: true}); err == nil {
		t.Fatal("external scanner mount was accepted")
	}
}

func TestWriteArtifactsPublishesHashedNormalizedEvidence(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	repo := repository.Repository{Root: root, Config: policy.Config{SupplyChain: policy.SupplyChain{ArtifactSecurity: policy.ArtifactSecurity{OutputDirectory: ".code-polishy-reports/artifact-security"}}}}
	target := policy.ArtifactTarget{Name: "agent", Mode: "archive", Archive: "agent.tar"}
	now := time.Now().UTC()
	scanned := scanOutput{
		report: artifactReport{
			Version: 1, Target: "agent", Mode: "archive", Reference: "registry.example/agent:9.9.9",
			ImageID: "sha256:" + strings.Repeat("d", 64), ScannerVersion: "0.72.0", SourceImage: "scanner@example",
			ArchiveSHA256: strings.Repeat("a", 64), DatabaseSHA256: strings.Repeat("b", 64), SBOMSHA256: strings.Repeat("c", 64),
			StartedAt: now.Add(-time.Second), CompletedAt: now,
		},
		sbom: []byte("{\"bomFormat\":\"CycloneDX\",\"specVersion\":\"1.6\"}\n"),
	}
	relative, err := writeArtifacts(repo, target, scanned)
	if err != nil {
		t.Fatal(err)
	}
	directory := filepath.Join(root, filepath.FromSlash(relative))
	requirePublishedEvidenceFiles(t, directory)
	requirePublishedManifestDigests(t, directory)
	report := readPublishedArtifactReport(t, directory)
	requirePublishedArtifactReport(t, report)
	requireMarkdownArtifactIdentity(t, directory, report.Reference, report.ImageID)
}

type publishedArtifactReport struct {
	Version        int       `json:"version"`
	Target         string    `json:"target"`
	Mode           string    `json:"mode"`
	Reference      string    `json:"reference"`
	ImageID        string    `json:"imageId"`
	ScannerVersion string    `json:"scannerVersion"`
	ArchiveSHA256  string    `json:"archiveSha256"`
	DatabaseSHA256 string    `json:"databaseSha256"`
	SBOMSHA256     string    `json:"sbomSha256"`
	StartedAt      time.Time `json:"startedAt"`
	CompletedAt    time.Time `json:"completedAt"`
}

func requirePublishedEvidenceFiles(t *testing.T, directory string) {
	t.Helper()
	for _, name := range []string{"manifest.json", "report.json", "report.md", "sbom.cdx.json"} {
		info, statErr := os.Stat(filepath.Join(directory, name))
		if statErr != nil || !info.Mode().IsRegular() {
			t.Fatalf("missing artifact evidence %s: %v", name, statErr)
		}
	}
}

func requirePublishedManifestDigests(t *testing.T, directory string) {
	t.Helper()
	manifestPayload, err := os.ReadFile(filepath.Join(directory, "manifest.json"))
	if err != nil {
		t.Fatal(err)
	}
	var manifest struct {
		Version int `json:"version"`
		Files   []struct {
			Name   string `json:"name"`
			SHA256 string `json:"sha256"`
		} `json:"files"`
	}
	if err := json.Unmarshal(manifestPayload, &manifest); err != nil {
		t.Fatal(err)
	}
	if manifest.Version != 1 || len(manifest.Files) != 3 {
		t.Fatalf("published evidence manifest = %+v", manifest)
	}
	for _, entry := range manifest.Files {
		payload, readErr := os.ReadFile(filepath.Join(directory, entry.Name))
		if readErr != nil {
			t.Fatalf("manifest entry %q: %v", entry.Name, readErr)
		}
		digest := fmt.Sprintf("%x", sha256.Sum256(payload))
		if entry.SHA256 != digest {
			t.Fatalf("manifest digest for %q = %q, computed %q", entry.Name, entry.SHA256, digest)
		}
	}
}

func readPublishedArtifactReport(t *testing.T, directory string) publishedArtifactReport {
	t.Helper()
	reportPayload, err := os.ReadFile(filepath.Join(directory, "report.json"))
	if err != nil {
		t.Fatal(err)
	}
	var report publishedArtifactReport
	if err := json.Unmarshal(reportPayload, &report); err != nil {
		t.Fatal(err)
	}
	return report
}

func requirePublishedArtifactReport(t *testing.T, report publishedArtifactReport) {
	t.Helper()
	if report.Version != 1 || report.Target != "agent" || report.Mode != "archive" ||
		report.Reference != "registry.example/agent:9.9.9" || report.ImageID != "sha256:"+strings.Repeat("d", 64) ||
		report.ScannerVersion != "0.72.0" || report.ArchiveSHA256 != strings.Repeat("a", 64) ||
		report.DatabaseSHA256 != strings.Repeat("b", 64) || report.SBOMSHA256 != strings.Repeat("c", 64) ||
		!report.StartedAt.Before(report.CompletedAt) {
		t.Fatalf("published artifact report = %+v", report)
	}
}

func requireMarkdownArtifactIdentity(t *testing.T, directory, reference, imageID string) {
	t.Helper()
	markdown, err := os.ReadFile(filepath.Join(directory, "report.md"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(markdown), reference) || !strings.Contains(string(markdown), imageID) {
		t.Fatalf("human evidence omitted artifact identity: %q", markdown)
	}
}

func TestRunPublishesEvidenceThroughTheScannerBoundary(t *testing.T) {
	root := t.TempDir()
	policyRoot := scannerFixture(t, root)
	archive := filepath.Join(root, "agent.tar")
	if err := os.WriteFile(archive, []byte("target image"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "Dockerfile"), []byte("FROM scratch\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	repo := repository.Repository{
		Root: root, PolicyRoot: policyRoot,
		Config: policy.Config{SupplyChain: policy.SupplyChain{ArtifactSecurity: policy.ArtifactSecurity{
			OutputDirectory: ".code-polishy-reports/artifact-security",
			Targets: []policy.ArtifactTarget{
				{Name: "agent", Mode: "archive", Archive: "agent.tar"},
				{Name: "image", Mode: "dockerfile", Dockerfile: "Dockerfile", Context: "."},
				{Name: "producer", Mode: "command", Producer: &policy.ArtifactProducer{
					Argv: []string{"build-artifact"}, Cwd: ".", Manifest: "manifest.json", TimeoutSeconds: 30,
				}},
			},
		}}},
	}
	boundary := newScannerBoundary(t, policyRoot)
	result := Run(t.Context(), repo, boundary)
	if len(result.Findings) != 0 || len(result.Notes) != 5 || !strings.Contains(result.Notes[0], "unix:///var/run/docker.sock (rootful)") || !slices.Equal(result.ScannedTargets, []string{"agent", "image", "producer"}) {
		t.Fatalf("artifact security result = %+v", result)
	}
	planned := append(PreparationCommands(repo), ScanCommands(repo)...)
	if len(boundary.commands) != len(planned) {
		t.Fatalf("artifact security ran %d commands, planned %d", len(boundary.commands), len(planned))
	}
	for index, command := range boundary.commands {
		if !MatchesPlannedCommand(planned[index], command) {
			t.Fatalf("artifact security command %d: expected=%+v actual=%+v", index+1, planned[index], command)
		}
	}
	for _, target := range []string{"agent", "image", "producer", "code-polishy-scanner"} {
		output := filepath.Join(root, ".code-polishy-reports", "artifact-security", target)
		runs, readErr := os.ReadDir(output)
		if readErr != nil || len(runs) != 1 || !runs[0].IsDir() {
			t.Fatalf("%s report runs = %v, error = %v", target, runs, readErr)
		}
		output = filepath.Join(output, runs[0].Name())
		for _, name := range []string{"manifest.json", "report.json", "report.md", "sbom.cdx.json"} {
			if info, statErr := os.Stat(filepath.Join(output, name)); statErr != nil || !info.Mode().IsRegular() {
				t.Fatalf("%s evidence %s: %v", target, name, statErr)
			}
		}
	}
}

func TestScannerFindingsIdentifyReleaseOwnership(t *testing.T) {
	root := t.TempDir()
	policyRoot := scannerFixture(t, root)
	if err := os.WriteFile(filepath.Join(root, "application.tar"), []byte("application image"), 0o600); err != nil {
		t.Fatal(err)
	}
	repo := repository.Repository{Root: root, PolicyRoot: policyRoot, Config: policy.Config{
		SupplyChain: policy.SupplyChain{ArtifactSecurity: policy.ArtifactSecurity{Targets: []policy.ArtifactTarget{
			{Name: "application", Mode: "archive", Archive: "application.tar"},
		}}},
	}}
	boundary := newScannerBoundary(t, policyRoot)
	boundary.blockingFindings = []map[string]any{{
		"VulnerabilityID": "CVE-2026-111943", "PkgName": "stdlib",
		"PkgIdentifier":    map[string]any{"PURL": "pkg:golang/stdlib@v1.26.6"},
		"InstalledVersion": "v1.26.6", "FixedVersion": "1.26.10", "Severity": "HIGH",
		"Title": "crypto/x509: Man-in-the-middle attacks via untrusted intermediate certificates",
	}}
	result := Run(t.Context(), repo, boundary)
	if len(result.Findings) != 2 {
		t.Fatalf("scanner and application vulnerabilities did not both remain blocking: %+v", result)
	}
	scanner := policy.NormalizeFinding(result.Findings[0])
	application := policy.NormalizeFinding(result.Findings[1])
	for _, finding := range []policy.Finding{scanner, application} {
		if finding.Check != "artifactSecurity.vulnerability" || finding.Severity != policy.FindingError ||
			finding.Vulnerability == nil || finding.Vulnerability.Advisory != "CVE-2026-111943" {
			t.Fatalf("vulnerability was hidden or replaced: %+v", finding)
		}
	}
	requireScannerFindingOwnership(t, scanner, boundary.version)
	if application.Path != "application.tar" || application.Vulnerability.Scope != "application" ||
		strings.Contains(application.Message, "Code Polishy's scanner") || !strings.Contains(application.Remediation.Summary, "rebuild the declared target") ||
		application.Fingerprint == scanner.Fingerprint {
		t.Fatalf("application finding acquired scanner ownership: %+v", application)
	}
}

func requireScannerFindingOwnership(t *testing.T, scanner policy.Finding, version string) {
	t.Helper()
	if scanner.Path != policy.LockFilename || scanner.Vulnerability.Scope != policy.LockFilename ||
		!strings.Contains(scanner.Message, "Code Polishy's scanner") || !strings.Contains(scanner.Message, version) ||
		!strings.Contains(scanner.Message, "docker.io/aquasec/trivy@sha256:") {
		t.Fatalf("scanner vulnerability did not identify its release owner and exact scanner: %+v", scanner)
	}
	for _, phrase := range []string{"authenticated scanner assessment", "No fixed scanner package revision has been established", "Rebuilding application artifacts cannot repair"} {
		if !strings.Contains(scanner.Remediation.Summary, phrase) {
			t.Errorf("scanner remediation omitted %q: %s", phrase, scanner.Remediation.Summary)
		}
	}
}

func TestArtifactSecurityCoverageAndToolsFailClosed(t *testing.T) {
	root := t.TempDir()
	repo := repository.Repository{
		Root: root, PolicyRoot: root,
		Config: policy.Config{SupplyChain: policy.SupplyChain{ArtifactSecurity: policy.ArtifactSecurity{Targets: []policy.ArtifactTarget{{
			Name: "agent", Mode: "command", Dockerfile: "Dockerfile", Archive: "agent.tar", OpenVEX: "security/agent.openvex.json",
			Producer: &policy.ArtifactProducer{Argv: []string{"tools/missing-producer"}, Cwd: "."},
		}}}}},
	}
	coverage := CoverageFindings(repo, nil)
	if len(coverage) != 3 {
		t.Fatalf("artifact coverage findings = %+v", coverage)
	}
	tools := ToolFindings(repo)
	subjects := map[string]bool{}
	for _, finding := range tools {
		subjects[finding.Subject] = true
	}
	if !subjects["trivy"] || !subjects["agent"] {
		t.Fatalf("artifact tool findings = %+v", tools)
	}
}

func TestRunFailsClosedBeforeArtifactMutation(t *testing.T) {
	root := t.TempDir()
	policyRoot := scannerFixture(t, root)
	repo := repository.Repository{
		Root: root, PolicyRoot: policyRoot,
		Config: policy.Config{SupplyChain: policy.SupplyChain{ArtifactSecurity: policy.ArtifactSecurity{
			Targets: []policy.ArtifactTarget{{Name: "agent", Mode: "archive", Archive: "agent.tar"}},
		}}},
	}
	unavailable := Run(t.Context(), repo, unavailableScannerBoundary{})
	if len(unavailable.ScannedTargets) != 0 || len(unavailable.Findings) != 1 || unavailable.Findings[0].Subject != "scanner:docker-daemon" ||
		!strings.Contains(unavailable.Findings[0].Message, "scanner unavailable") {
		t.Fatalf("scanner startup failure = %+v", unavailable)
	}
}

func TestPartialArtifactScanRetainsOnlyCompletedTargetObservations(t *testing.T) {
	root := t.TempDir()
	policyRoot := scannerFixture(t, root)
	if err := os.WriteFile(filepath.Join(root, "available.tar"), []byte("target image"), 0o600); err != nil {
		t.Fatal(err)
	}
	repo := repository.Repository{Root: root, PolicyRoot: policyRoot, Config: policy.Config{
		SupplyChain: policy.SupplyChain{ArtifactSecurity: policy.ArtifactSecurity{Targets: []policy.ArtifactTarget{
			{Name: "missing", Mode: "archive", Archive: "missing.tar"},
			{Name: "available", Mode: "archive", Archive: "available.tar"},
		}}},
	}}
	result := Run(t.Context(), repo, newScannerBoundary(t, policyRoot))
	if !slices.Equal(result.ScannedTargets, []string{"available"}) || len(result.Findings) != 1 || result.Findings[0].Subject != "missing:prepare" {
		t.Fatalf("partial scan = %+v", result)
	}
	assessments := []policy.VulnerabilityAssessment{}
	for _, target := range repo.Config.SupplyChain.ArtifactSecurity.Targets {
		assessments = append(assessments, policy.VulnerabilityAssessment{ID: target.Name, Ecosystem: policy.ContainerEcosystem, Scope: target.Name, Expires: policy.Date{Time: time.Now().AddDate(0, 0, 7)}})
	}
	findings, _ := policy.ApplyVulnerabilityAssessments(result.Findings, assessments, time.Now(), policy.VulnerabilityObservations{ContainerTargets: result.ScannedTargets})
	if len(findings) != 2 || findings[1].Check != "policy.vulnerabilityAssessmentUnused" || findings[1].Subject != "available" {
		t.Fatalf("assessment usage did not follow completed scans: %+v", findings)
	}
}

func TestPlannedArtifactAuthorizationIsExactAtTheSecurityBoundary(t *testing.T) {
	repo := repository.Repository{Config: policy.Config{SupplyChain: policy.SupplyChain{ArtifactSecurity: policy.ArtifactSecurity{Targets: []policy.ArtifactTarget{
		{Name: "archive", Mode: "archive"},
		{Name: "image", Mode: "dockerfile"},
		{Name: "producer", Mode: "command", Producer: &policy.ArtifactProducer{
			Argv: []string{"build-artifact"}, Cwd: "build", Environment: []string{"MODE"}, TimeoutSeconds: 60,
		}},
	}}}}}
	plans := append(PreparationCommands(repo), ScanCommands(repo)...)
	if len(plans) == 0 {
		t.Fatal("artifact process plan is empty")
	}
	for _, expected := range plans {
		actual := expected
		if strings.HasPrefix(expected.Name, governedDockerCommandPrefix) {
			actual.Argv = []string{"docker", "version"}
		} else {
			actual.EnvironmentOverrides = []string{"CODE_POLISHY_ARTIFACT_OUTPUT=/private/output"}
		}
		if !MatchesPlannedCommand(expected, actual) {
			t.Fatalf("authorized artifact command was refused: expected=%+v actual=%+v", expected, actual)
		}
		actual.ExclusiveResources = nil
		if MatchesPlannedCommand(expected, actual) {
			t.Fatalf("artifact command escaped its resource boundary: %+v", actual)
		}
	}
	if !IsCleanupCommand(policy.Command{Name: "artifact-security-docker-target-image-remove"}) ||
		IsCleanupCommand(policy.Command{Name: "artifact-security-producer-remove"}) {
		t.Fatal("artifact cleanup boundary was not exact")
	}
}

type scannerBoundary struct {
	architecture     string
	endpoint         string
	rootless         bool
	databaseError    error
	t                *testing.T
	commands         []policy.Command
	containers       map[string][]string
	findings         []map[string]any
	blockingFindings []map[string]any
	imageID          string
	version          string
}

type unavailableScannerBoundary struct{}

func (unavailableScannerBoundary) runPlain(context.Context, string, policy.Command) error {
	return fmt.Errorf("scanner unavailable")
}

func (unavailableScannerBoundary) runOutput(context.Context, string, policy.Command) (runner.Result, runner.Output, error) {
	return runner.Result{}, runner.Output{Stderr: []byte("scanner unavailable")}, fmt.Errorf("scanner unavailable")
}

func newScannerBoundary(t *testing.T, policyRoot string) *scannerBoundary {
	t.Helper()
	var manifest struct {
		TrivyVersion string          `json:"version"`
		OpenVEX      json.RawMessage `json:"openVex"`
	}
	data, err := os.ReadFile("../../artifact-security/scanner-manifest.json")
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(data, &manifest); err != nil {
		t.Fatal(err)
	}
	version := []byte(manifest.TrivyVersion)
	payload := manifest.OpenVEX

	var document struct {
		Statements []struct {
			Vulnerability struct {
				Name string `json:"name"`
			} `json:"vulnerability"`
			Products []struct {
				ID string `json:"@id"`
			} `json:"products"`
		} `json:"statements"`
	}
	if err := json.Unmarshal(payload, &document); err != nil {
		t.Fatal(err)
	}
	findings := make([]map[string]any, 0, len(document.Statements))
	for _, statement := range document.Statements {
		if statement.Vulnerability.Name == "" || len(statement.Products) != 1 || statement.Products[0].ID == "" {
			t.Fatalf("scanner assessment cannot seed boundary findings: %+v", statement)
		}
		version := "1.0.0"
		if _, value, found := strings.Cut(statement.Products[0].ID, "@"); found && value != "" {
			version = value
		}
		findings = append(findings, map[string]any{
			"VulnerabilityID":  statement.Vulnerability.Name,
			"PkgName":          "scanner-dependency",
			"PkgIdentifier":    map[string]any{"PURL": statement.Products[0].ID},
			"InstalledVersion": version,
			"Severity":         "HIGH",
			"Title":            "scanner dependency finding",
		})
	}
	return &scannerBoundary{
		t: t, containers: map[string][]string{}, findings: findings,
		imageID: "sha256:" + bytesSHA256([]byte(archiveFixtureConfig)),
		version: strings.TrimSpace(string(version)),
	}
}

func (boundary *scannerBoundary) runPlain(ctx context.Context, root string, command policy.Command) error {
	if len(command.Argv) > 0 && command.Argv[0] != "docker" {
		output := ""
		for _, value := range command.EnvironmentOverrides {
			if path, found := strings.CutPrefix(value, "CODE_POLISHY_ARTIFACT_OUTPUT="); found {
				output = path
			}
		}
		if output == "" {
			return fmt.Errorf("artifact producer omitted its private output")
		}
		archive := filepath.Join(output, "image.tar")
		if err := os.WriteFile(archive, []byte("target image"), 0o600); err != nil {
			return err
		}
		manifest := []byte(`{"version":1,"archive":"image.tar","reference":"produced-image"}`)
		return os.WriteFile(filepath.Join(output, "manifest.json"), manifest, 0o600)
	}
	_, _, err := runner.RunCaptured(ctx, boundary, root, command, runner.CaptureOutput)
	return err
}

func (boundary *scannerBoundary) runOutput(_ context.Context, _ string, command policy.Command) (runner.Result, runner.Output, error) {
	arguments := command.Argv
	if len(arguments) < 2 || arguments[0] != "docker" {
		return runner.Result{}, runner.Output{}, fmt.Errorf("unexpected external command %v", arguments)
	}
	output := runner.Output{}
	switch arguments[1] {
	case "version":
		output.Stdout = []byte("27.0.0\n")
	case "context":
		output.Stdout = []byte(boundary.dockerEndpoint() + "\n")
	case "info":
		architecture := boundary.architecture
		if architecture == "" {
			architecture = "amd64"
		}
		output.Stdout = []byte(architecture + " " + boundary.securityOptions() + "\n")
	case "image":
		var err error
		output, err = boundary.imageCommand(arguments[2:])
		if err != nil {
			return runner.Result{}, output, err
		}
	case "container":
		var err error
		output, err = boundary.containerCommand(arguments[2:])
		if err != nil {
			return runner.Result{}, output, err
		}
	default:
		return runner.Result{}, output, fmt.Errorf("unsupported Docker command %v", arguments)
	}
	return runner.Result{ExitStatus: 0}, output, nil
}

func (boundary *scannerBoundary) imageCommand(arguments []string) (runner.Output, error) {
	if len(arguments) == 0 {
		return runner.Output{}, fmt.Errorf("missing image operation")
	}
	switch arguments[0] {
	case "pull", "build", "rm":
		return runner.Output{}, nil
	case "inspect":
		format, _ := flagValue(arguments, "--format")
		if strings.Contains(format, "RepoDigests") {
			return runner.Output{Stdout: []byte(`["` + arguments[len(arguments)-1] + `"]` + "\n")}, nil
		}
		return runner.Output{Stdout: []byte("sha256:" + strings.Repeat("b", 64) + "\n")}, nil
	case "save":
		path, ok := flagValue(arguments, "--output")
		if !ok {
			return runner.Output{}, fmt.Errorf("image save omitted output")
		}
		if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
			return runner.Output{}, err
		}
		if arguments[len(arguments)-1] != "sha256:"+strings.Repeat("b", 64) {
			return runner.Output{}, fmt.Errorf("image save did not use the inspected immutable identity")
		}
		payload := fixtureDockerArchive(boundary.t, []archiveFixtureEntry{
			{name: "manifest.json", body: `[{"Config":"image.json","Layers":[]}]`},
			{name: "image.json", body: archiveFixtureConfig},
		})
		return runner.Output{}, os.WriteFile(path, payload, 0o600)
	default:
		return runner.Output{}, fmt.Errorf("unsupported image operation %v", arguments)
	}
}

func (boundary *scannerBoundary) containerCommand(arguments []string) (runner.Output, error) {
	if len(arguments) == 0 {
		return runner.Output{}, fmt.Errorf("missing container operation")
	}
	switch arguments[0] {
	case "create":
		name, ok := flagValue(arguments, "--name")
		if !ok {
			return runner.Output{}, fmt.Errorf("container omitted name")
		}
		boundary.containers[name] = append([]string{}, arguments...)
		return runner.Output{Stdout: []byte(name + "\n")}, nil
	case "start":
		name := arguments[len(arguments)-1]
		created, ok := boundary.containers[name]
		if !ok {
			return runner.Output{}, fmt.Errorf("unknown container %s", name)
		}
		return boundary.startContainer(created)
	case "rm":
		return runner.Output{}, nil
	default:
		return runner.Output{}, fmt.Errorf("unsupported container operation %v", arguments)
	}
}

func (boundary *scannerBoundary) startContainer(arguments []string) (runner.Output, error) {
	if slices.Contains(arguments, "version") {
		return runner.Output{Stdout: []byte("Version: " + boundary.version + "\n")}, nil
	}
	if slices.Contains(arguments, "--download-db-only") {
		if boundary.databaseError != nil {
			return runner.Output{}, boundary.databaseError
		}
		cache, ok := mountSource(arguments, "/cache")
		if !ok {
			return runner.Output{}, fmt.Errorf("database download omitted cache")
		}
		directory := filepath.Join(cache, "db")
		if err := os.MkdirAll(directory, 0o700); err != nil {
			return runner.Output{}, err
		}
		now := time.Now().UTC()
		metadata, err := json.Marshal(map[string]any{
			"Version": 2, "NextUpdate": now.Add(time.Hour), "UpdatedAt": now.Add(-time.Hour), "DownloadedAt": now,
		})
		if err != nil {
			return runner.Output{}, err
		}
		if err := os.WriteFile(filepath.Join(directory, "metadata.json"), metadata, 0o600); err != nil {
			return runner.Output{}, err
		}
		return runner.Output{}, os.WriteFile(filepath.Join(directory, "trivy.db"), []byte("database"), 0o600)
	}
	format, _ := flagValue(arguments, "--format")
	switch format {
	case "json":
		return runner.Output{}, boundary.writeVulnerabilityReport(arguments)
	case "cyclonedx":
		output, ok := mountSource(arguments, "/output")
		if !ok {
			return runner.Output{}, fmt.Errorf("SBOM scan omitted output")
		}
		return runner.Output{}, os.WriteFile(filepath.Join(output, "sbom.json"), []byte(`{"bomFormat":"CycloneDX","specVersion":"1.6"}`), 0o600)
	default:
		return runner.Output{}, fmt.Errorf("unsupported scanner invocation %v", arguments)
	}
}

func (boundary *scannerBoundary) writeVulnerabilityReport(arguments []string) error {
	outputRoot, ok := mountSource(arguments, "/output")
	if !ok {
		return fmt.Errorf("vulnerability scan omitted output")
	}
	containerOutput, ok := flagValue(arguments, "--output")
	if !ok {
		return fmt.Errorf("vulnerability scan omitted report path")
	}
	findings := append([]map[string]any{}, boundary.blockingFindings...)
	archive, archiveFound := mountSource(arguments, "/input/image.tar")
	if archiveFound && !slices.Contains(arguments, "--vex") {
		if filepath.Base(filepath.Dir(archive)) == "code-polishy-scanner" {
			findings = append(findings, boundary.findings...)
		}
	}
	report := map[string]any{
		"SchemaVersion": 2,
		"Trivy":         map[string]any{"Version": boundary.version},
		"ArtifactType":  "container_image",
		"Metadata":      map[string]any{"ImageID": boundary.imageID},
		"Results":       []map[string]any{{"Target": "scanner", "Vulnerabilities": findings}},
	}
	payload, err := json.Marshal(report)
	if err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(outputRoot, filepath.Base(containerOutput)), payload, 0o600)
}

func flagValue(arguments []string, name string) (string, bool) {
	for index := 0; index+1 < len(arguments); index++ {
		if arguments[index] == name {
			return arguments[index+1], true
		}
	}
	return "", false
}

func mountSource(arguments []string, target string) (string, bool) {
	for index := 0; index+1 < len(arguments); index++ {
		if arguments[index] != "--mount" {
			continue
		}
		fields := strings.Split(arguments[index+1], ",")
		source := ""
		destination := ""
		for _, field := range fields {
			if value, found := strings.CutPrefix(field, "src="); found {
				source = value
			}
			if value, found := strings.CutPrefix(field, "dst="); found {
				destination = value
			}
		}
		if destination == target {
			return source, source != ""
		}
	}
	return "", false
}

func (double unavailableScannerBoundary) Execute(ctx context.Context, invocation runner.Invocation) (runner.Result, runner.Output, error) {
	if invocation.Capture != runner.CaptureNone {
		return double.runOutput(ctx, invocation.Root, invocation.Command)
	}
	return runner.Result{}, runner.Output{}, double.runPlain(ctx, invocation.Root, invocation.Command)
}

func (double *scannerBoundary) Execute(ctx context.Context, invocation runner.Invocation) (runner.Result, runner.Output, error) {
	double.commands = append(double.commands, invocation.Command)
	if invocation.Capture != runner.CaptureNone {
		return double.runOutput(ctx, invocation.Root, invocation.Command)
	}
	return runner.Result{}, runner.Output{}, double.runPlain(ctx, invocation.Root, invocation.Command)
}

func TestCommandProducerPublishesThroughPrivateOutput(t *testing.T) {
	t.Setenv("CODE_POLISHY_PRODUCER_PROCESS", "1")
	t.Setenv("CODE_POLISHY_PRODUCER_SELECTED", "selected")
	t.Setenv("CODE_POLISHY_PRODUCER_UNSELECTED", "hidden")
	t.Setenv("CODE_POLISHY_ARTIFACT_OUTPUT", "wrong-inherited-output")
	executable, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	root := t.TempDir()
	state := &scannerRuntime{root: t.TempDir(), client: dockerClient{executor: runner.OSRunner{Stdout: os.Stdout, Stderr: os.Stderr}}, policy: scannerPolicy{MaximumArchiveBytes: 1024}}
	target := policy.ArtifactTarget{Name: "process", Mode: "command", Producer: &policy.ArtifactProducer{
		Argv: []string{executable, "-test.run=^TestArtifactProducerProcess$"}, Cwd: ".", Manifest: "manifest.json", TimeoutSeconds: 30,
		Environment: []string{"CODE_POLISHY_PRODUCER_PROCESS", "CODE_POLISHY_PRODUCER_SELECTED", "CODE_POLISHY_ARTIFACT_OUTPUT"},
	}}
	artifact, err := prepareCommandArtifact(t.Context(), repository.Repository{Root: root}, state, target)
	if err != nil {
		t.Fatal(err)
	}
	output := filepath.Join(state.root, "targets", target.Name)
	expectedArchive, err := filepath.EvalSymlinks(filepath.Join(output, "image.tar"))
	if err != nil {
		t.Fatal(err)
	}
	if artifact.archive != expectedArchive || artifact.reference != "process-image" {
		t.Fatalf("artifact = %+v", artifact)
	}
	data, err := os.ReadFile(artifact.archive)
	if err != nil || string(data) != output {
		t.Fatalf("producer output = %q, error = %v", data, err)
	}
}

func TestArtifactProducerProcess(t *testing.T) {
	if os.Getenv("CODE_POLISHY_PRODUCER_PROCESS") != "1" {
		return
	}
	output := os.Getenv("CODE_POLISHY_ARTIFACT_OUTPUT")
	info, err := os.Stat(output)
	if err != nil || !info.IsDir() || info.Mode().Perm()&0o077 != 0 {
		t.Fatalf("private output %q: %v", output, err)
	}
	if os.Getenv("CODE_POLISHY_PRODUCER_SELECTED") != "selected" || os.Getenv("CODE_POLISHY_PRODUCER_UNSELECTED") != "" {
		t.Fatal("producer environment selection changed")
	}
	if err := os.WriteFile(filepath.Join(output, "image.tar"), []byte(output), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(output, "manifest.json"), []byte(`{"version":1,"archive":"image.tar","reference":"process-image"}`), 0o600); err != nil {
		t.Fatal(err)
	}
}
