package release

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

const oldestLauncherManifestVersion = 2

type manifestDocument struct {
	ManifestVersion         int             `json:"manifestVersion"`
	CodePolishyVersion      string          `json:"codePolishyVersion"`
	SourceRevision          string          `json:"sourceRevision"`
	Host                    string          `json:"host"`
	Features                []string        `json:"features"`
	Tools                   json.RawMessage `json:"tools"`
	ReleaseDigest           string          `json:"releaseDigest"`
	ContentDigest           string          `json:"contentDigest"`
	CapabilityCatalogSHA256 string          `json:"capabilityCatalogSha256,omitempty"`
	SkillPresetSHA256       string          `json:"skillPresetSha256,omitempty"`
	EntryCount              int             `json:"entryCount"`
	Entries                 []Entry         `json:"entries"`
}

type manifestToolsV2 struct {
	Go          string `json:"go"`
	Govulncheck string `json:"govulncheck"`
	Node        string `json:"node"`
	OSVScanner  string `json:"osv-scanner"`
	PNPM        string `json:"pnpm"`
	Ruff        string `json:"ruff"`
	Shellcheck  string `json:"shellcheck"`
	Staticcheck string `json:"staticcheck"`
}

type manifestToolsV3 struct {
	Go          string `json:"go"`
	Govulncheck string `json:"govulncheck"`
	Node        string `json:"node"`
	OSVScanner  string `json:"osv-scanner"`
	PNPM        string `json:"pnpm"`
	Ruff        string `json:"ruff"`
	Shellcheck  string `json:"shellcheck"`
	Staticcheck string `json:"staticcheck"`
	Ty          string `json:"ty"`
}

type manifestToolsV4 struct {
	Go          string `json:"go"`
	Govulncheck string `json:"govulncheck"`
	Node        string `json:"node"`
	OSVScanner  string `json:"osv-scanner"`
	PNPM        string `json:"pnpm"`
	Python      string `json:"python"`
	Ruff        string `json:"ruff"`
	Shellcheck  string `json:"shellcheck"`
	Staticcheck string `json:"staticcheck"`
	Ty          string `json:"ty"`
	Vulture     string `json:"vulture"`
}

type manifestToolsV5 struct {
	manifestToolsV4
	Packaging string `json:"packaging"`
}

type manifestToolsV7 struct {
	manifestToolsV5
	Rust    string `json:"rust"`
	Nextest string `json:"cargo-nextest"`
}

type manifestToolsV8 struct {
	manifestToolsV7
	Deadcode string `json:"deadcode"`
}

func ReadLauncherManifest(releaseDir string) (Manifest, bool, error) {
	return readManifest(releaseDir, parseLauncherManifest)
}

func readManifest(releaseDir string, parse func([]byte, string) (Manifest, error)) (Manifest, bool, error) {
	source := filepath.Join(releaseDir, ManifestFilename)
	data, err := os.ReadFile(source)
	if errors.Is(err, os.ErrNotExist) {
		return Manifest{}, false, nil
	}
	if err != nil {
		return Manifest{}, false, fmt.Errorf("read %s: %w", source, err)
	}
	manifest, err := parse(data, source)
	return manifest, true, err
}

func parseLauncherManifest(data []byte, source string) (Manifest, error) {
	document := manifestDocument{}
	if err := decodeExactly(data, source, &document); err != nil {
		return Manifest{}, err
	}
	if document.ManifestVersion == ManifestVersion {
		return parseManifest(data, source)
	}
	if document.ManifestVersion < oldestLauncherManifestVersion || document.ManifestVersion >= ManifestVersion {
		return Manifest{}, fmt.Errorf(
			"%s records manifest version %d; this Code Polishy launcher reads versions %d through %d",
			source, document.ManifestVersion, oldestLauncherManifestVersion, ManifestVersion,
		)
	}
	tools, err := parseHistoricalManifestTools(document.Tools, source, document.ManifestVersion)
	if err != nil {
		return Manifest{}, err
	}
	manifest := document.manifest(tools)
	if err := validateManifestIdentity(manifest, source); err != nil {
		return Manifest{}, err
	}
	if err := validateEntries(manifest, source); err != nil {
		return Manifest{}, err
	}
	return manifest, nil
}

func parseHistoricalManifestTools(data []byte, source string, version int) (Tools, error) {
	switch {
	case version >= 8:
		return decodeToolsV8(data, source)
	case version >= 7:
		return decodeToolsV7(data, source)
	case version >= 5:
		return decodeToolsV5(data, source)
	case version == 2:
		return decodeToolsV2(data, source)
	case version == 3:
		return decodeToolsV3(data, source)
	default:
		return decodeToolsV4(data, source)
	}
}

func decodeToolsV8(data []byte, source string) (Tools, error) {
	wire := manifestToolsV8{}
	if err := decodeExactly(data, source+" tools", &wire); err != nil {
		return Tools{}, err
	}
	result := wire.manifestToolsV4.tools()
	result.Packaging, result.Rust, result.Nextest, result.Deadcode = wire.Packaging, wire.Rust, wire.Nextest, wire.Deadcode
	return result, nil
}

func decodeToolsV7(data []byte, source string) (Tools, error) {
	wire := manifestToolsV7{}
	if err := decodeExactly(data, source+" tools", &wire); err != nil {
		return Tools{}, err
	}
	result := wire.manifestToolsV4.tools()
	result.Packaging, result.Rust, result.Nextest = wire.Packaging, wire.Rust, wire.Nextest
	return result, nil
}

func decodeToolsV5(data []byte, source string) (Tools, error) {
	wire := manifestToolsV5{}
	if err := decodeExactly(data, source+" tools", &wire); err != nil {
		return Tools{}, err
	}
	result := wire.manifestToolsV4.tools()
	result.Packaging = wire.Packaging
	return result, nil
}

func decodeToolsV2(data []byte, source string) (Tools, error) {
	wire := manifestToolsV2{}
	if err := decodeExactly(data, source+" tools", &wire); err != nil {
		return Tools{}, err
	}
	return wire.tools(), nil
}

func decodeToolsV3(data []byte, source string) (Tools, error) {
	wire := manifestToolsV3{}
	if err := decodeExactly(data, source+" tools", &wire); err != nil {
		return Tools{}, err
	}
	return wire.tools(), nil
}

func decodeToolsV4(data []byte, source string) (Tools, error) {
	wire := manifestToolsV4{}
	if err := decodeExactly(data, source+" tools", &wire); err != nil {
		return Tools{}, err
	}
	return wire.tools(), nil
}

func (document manifestDocument) manifest(tools Tools) Manifest {
	return Manifest{
		ManifestVersion: document.ManifestVersion, CodePolishyVersion: document.CodePolishyVersion,
		SourceRevision: document.SourceRevision, Host: document.Host, Features: document.Features, Tools: tools,
		ReleaseDigest: document.ReleaseDigest, ContentDigest: document.ContentDigest,
		CapabilityCatalogSHA256: document.CapabilityCatalogSHA256,
		SkillPresetSHA256:       document.SkillPresetSHA256,
		EntryCount:              document.EntryCount, Entries: document.Entries,
	}
}

func (wire manifestToolsV2) tools() Tools {
	return Tools{
		Go: wire.Go, Govulncheck: wire.Govulncheck, Node: wire.Node, OSVScanner: wire.OSVScanner,
		PNPM: wire.PNPM, Ruff: wire.Ruff, Shellcheck: wire.Shellcheck, Staticcheck: wire.Staticcheck,
	}
}

func (wire manifestToolsV3) tools() Tools {
	return Tools{
		Go: wire.Go, Govulncheck: wire.Govulncheck, Node: wire.Node, OSVScanner: wire.OSVScanner,
		PNPM: wire.PNPM, Ruff: wire.Ruff, Shellcheck: wire.Shellcheck, Staticcheck: wire.Staticcheck, Ty: wire.Ty,
	}
}

func (wire manifestToolsV4) tools() Tools {
	return Tools{
		Go: wire.Go, Govulncheck: wire.Govulncheck, Node: wire.Node, OSVScanner: wire.OSVScanner,
		PNPM: wire.PNPM, Python: wire.Python, Ruff: wire.Ruff, Shellcheck: wire.Shellcheck,
		Staticcheck: wire.Staticcheck, Ty: wire.Ty, Vulture: wire.Vulture,
	}
}
