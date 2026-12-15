package architecturereview

import (
	"context"
	cryptorand "crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"unicode/utf8"

	"github.com/riteofstring/code-polishy/internal/gaterun"
	"github.com/riteofstring/code-polishy/internal/repository"
	"github.com/riteofstring/code-polishy/internal/strictjson"
)

const (
	checkpointDirectory          = ".code-polishy-reports/checkpoint-gate"
	checkpointReceiptVersion     = 4
	packetFilename               = "packet.json"
	prepareMarkerFilename        = "prepare.json"
	defaultResultFilename        = "result.json"
	receiptFilename              = "receipt.json"
	maximumTemplateBytes         = 64 << 10
	maximumResultBytes           = 256 << 10
	maximumDesignBytes           = 256 << 10
	CheckpointScopeChanged       = "changed"
	CheckpointScopeDocumentation = "documentation"
	CheckpointReceiptPath        = ".code-polishy-reports/checkpoint-gate/receipt.json"
)

var (
	ErrInvalidInput        = errors.New("invalid review input")
	ErrCandidateChanged    = errors.New("review candidate changed")
	ErrOperational         = errors.New("review operational failure")
	errUnsafeArtifactPath  = errors.New("unsafe review artifact path")
	errMissingArtifactRoot = errors.New("review artifact root is missing")
)

type OperationalError struct {
	Operation string
	Err       error
}

func (err *OperationalError) Error() string {
	return fmt.Sprintf("%s: %v", err.Operation, err.Err)
}

func (err *OperationalError) Unwrap() error {
	return errors.Join(ErrOperational, err.Err)
}

type RecordCheckpointOptions struct {
	Base      string
	Candidate string
	Scope     string
	GateRun   gaterun.ExecutionEvidence
}

type CheckpointReceipt struct {
	Version   int                       `json:"version"`
	Base      string                    `json:"base"`
	Candidate string                    `json:"candidate"`
	Scope     string                    `json:"scope"`
	GateRun   gaterun.ExecutionEvidence `json:"gateRun"`
}

type RecordCheckpointResult struct {
	Receipt     CheckpointReceipt
	ReceiptPath string
}

func RecordCheckpoint(ctx context.Context, repo repository.Repository, options RecordCheckpointOptions) (RecordCheckpointResult, error) {
	return recordCheckpoint(reviewContext(ctx), repo, options)
}

type artifactHandle struct {
	path  string
	file  *os.File
	roots []*os.Root
}

func (directory *artifactHandle) Close() error {
	if directory == nil {
		return nil
	}
	if directory.file != nil {
		return directory.file.Close()
	}
	if len(directory.roots) > 0 {
		var result error
		for index := len(directory.roots) - 1; index >= 0; index-- {
			result = errors.Join(result, directory.roots[index].Close())
		}
		return result
	}
	return nil
}

func checkpointRoot(repo repository.Repository) (*artifactHandle, error) {
	return managedArtifactRoot(repo, checkpointDirectory, "checkpoint gate")
}

func managedArtifactRoot(repo repository.Repository, directory, label string) (*artifactHandle, error) {
	root, err := openArtifactRoot(repo.Root, artifactComponents(directory), true)
	if err != nil {
		return nil, artifactRootError(label, err, nil)
	}
	return root, nil
}

func artifactRootError(label string, err, missing error) error {
	if missing != nil && errors.Is(err, errMissingArtifactRoot) {
		return fmt.Errorf("%w: %s artifacts are unavailable", missing, label)
	}
	if errors.Is(err, errUnsafeArtifactPath) {
		return fmt.Errorf("%w: %s artifact root is not a contained directory", ErrInvalidInput, label)
	}
	return operational("open "+label+" artifact root", err)
}

func artifactComponents(name string) []string {
	components, err := artifactNameComponents(name)
	if err != nil {
		panic("invalid review artifact path")
	}
	return components
}

func artifactNameComponents(name string) ([]string, error) {
	if filepath.IsAbs(name) || strings.Contains(name, "\\") {
		return nil, errUnsafeArtifactPath
	}
	components := strings.Split(filepath.ToSlash(name), "/")
	if len(components) == 0 {
		return nil, errUnsafeArtifactPath
	}
	for _, component := range components {
		if component == "" || component == "." || component == ".." {
			return nil, errUnsafeArtifactPath
		}
	}
	return components, nil
}

func recordCheckpoint(ctx context.Context, repo repository.Repository, options RecordCheckpointOptions) (RecordCheckpointResult, error) {
	if err := validateCheckpointOptions(ctx, repo, options); err != nil {
		return RecordCheckpointResult{}, err
	}
	receipt := CheckpointReceipt{
		Version: checkpointReceiptVersion, Base: options.Base, Candidate: options.Candidate,
		Scope: options.Scope, GateRun: options.GateRun,
	}
	data, err := marshalArtifact(receipt)
	if err != nil {
		return RecordCheckpointResult{}, err
	}
	root, err := checkpointRoot(repo)
	if err != nil {
		return RecordCheckpointResult{}, err
	}
	defer root.Close()
	if err := root.writeArtifactAtomic(receiptFilename, data); err != nil {
		return RecordCheckpointResult{}, err
	}
	return RecordCheckpointResult{Receipt: receipt, ReceiptPath: CheckpointReceiptPath}, nil
}

func validateCheckpointOptions(ctx context.Context, repo repository.Repository, options RecordCheckpointOptions) error {
	if err := ctx.Err(); err != nil {
		return operational("record checkpoint gate receipt", err)
	}
	if err := validateCheckpointFields(options); err != nil {
		return err
	}
	return validateCheckpointCandidate(repo, options)
}

func validateCheckpointFields(options RecordCheckpointOptions) error {
	if !validRevision(options.Base) || !validRevision(options.Candidate) {
		return fmt.Errorf("%w: checkpoint revisions are malformed", ErrInvalidInput)
	}
	switch options.Scope {
	case CheckpointScopeChanged, CheckpointScopeDocumentation:
	default:
		return fmt.Errorf("%w: checkpoint scope is invalid", ErrInvalidInput)
	}
	if options.GateRun.Gate != gaterun.CheckpointGate {
		return fmt.Errorf("%w: checkpoint gate evidence is invalid", ErrInvalidInput)
	}
	if err := gaterun.ValidateExecutionEvidence(options.GateRun); err != nil {
		return fmt.Errorf("%w: checkpoint gate evidence is invalid: %v", ErrInvalidInput, err)
	}
	return nil
}

func validateCheckpointCandidate(repo repository.Repository, options RecordCheckpointOptions) error {
	candidate, err := repo.CleanHead()
	if err != nil {
		return err
	}
	if candidate != options.Candidate {
		return fmt.Errorf("%w: checkpoint candidate does not match clean HEAD", ErrCandidateChanged)
	}
	ancestor, err := repo.IsAncestor(options.Base, options.Candidate)
	if err != nil {
		return operational("validate checkpoint ancestry", err)
	}
	if !ancestor {
		return fmt.Errorf("%w: checkpoint base is not an ancestor of the candidate", ErrInvalidInput)
	}
	return nil
}

func cleanCandidateAtMergeBase(repo repository.Repository, reference string) (string, string, error) {
	candidate, err := repo.CleanHead()
	if err != nil {
		return "", "", err
	}
	base, err := repo.MergeBase(reference)
	if err != nil {
		return "", "", err
	}
	return base, candidate, nil
}

func ensureCandidateUnchanged(repo repository.Repository, candidate string) error {
	current, err := repo.CleanHead()
	if err != nil {
		if errors.Is(err, repository.ErrDirtyCandidate) {
			return fmt.Errorf("%w: %v", ErrCandidateChanged, err)
		}
		return err
	}
	if current != candidate {
		return fmt.Errorf("%w: candidate commit changed from %s to %s", ErrCandidateChanged, candidate, current)
	}
	return nil
}

func (directory *artifactHandle) writeArtifactAtomic(name string, data []byte) error {
	return writeArtifactAtomicAt(directory, name, data)
}

func (directory *artifactHandle) ensureDirectory(name, label string) error {
	return ensureArtifactDirectoryAt(directory, name, label)
}

func (directory *artifactHandle) readArtifact(name string, limit int) ([]byte, error) {
	return directory.readRegularFile(name, limit, false, "architecture review artifact")
}

func (directory *artifactHandle) readRegularFile(name string, limit int, requireContent bool, label string) ([]byte, error) {
	file, err := openArtifactFile(directory, name)
	if errors.Is(err, os.ErrNotExist) {
		return nil, fmt.Errorf("%w: %w: %s is missing", ErrInvalidInput, os.ErrNotExist, label)
	}
	if errors.Is(err, errUnsafeArtifactPath) {
		return nil, fmt.Errorf("%w: %s must be a regular file", ErrInvalidInput, label)
	}
	if err != nil {
		return nil, operational("open "+label, err)
	}
	defer file.Close()
	info, err := file.Stat()
	if err != nil {
		return nil, operational("inspect "+label, err)
	}
	if !info.Mode().IsRegular() {
		return nil, fmt.Errorf("%w: %s must be a regular file", ErrInvalidInput, label)
	}
	if info.Size() > int64(limit) {
		return nil, fmt.Errorf("%w: %s exceeds %d bytes", ErrInvalidInput, label, limit)
	}
	data, err := io.ReadAll(io.LimitReader(file, int64(limit)+1))
	if err != nil {
		return nil, operational("read "+label, err)
	}
	if len(data) > limit {
		return nil, fmt.Errorf("%w: %s exceeds %d bytes", ErrInvalidInput, label, limit)
	}
	if requireContent && strings.TrimSpace(string(data)) == "" {
		return nil, fmt.Errorf("%w: %s must not be empty", ErrInvalidInput, label)
	}
	return data, nil
}

func marshalArtifact(value any) ([]byte, error) {
	data, err := json.MarshalIndent(value, "", "  ")
	if err != nil {
		return nil, operational("encode review artifact", err)
	}
	return append(data, '\n'), nil
}

func sha256Hex(data []byte) string {
	digest := sha256.Sum256(data)
	return hex.EncodeToString(digest[:])
}

func temporaryArtifactName() (string, error) {
	data := make([]byte, 16)
	if _, err := cryptorand.Read(data); err != nil {
		return "", err
	}
	return ".architecture-review-" + hex.EncodeToString(data), nil
}

type packetDesignDocument struct {
	Path    string `json:"path"`
	Content string `json:"content"`
	SHA256  string `json:"sha256"`
}

func samePacketDocuments(left, right []packetDesignDocument) bool {
	if len(left) != len(right) {
		return false
	}
	for index := range left {
		if left[index] != right[index] {
			return false
		}
	}
	return true
}

func newReviewID() (string, error) {
	data := make([]byte, 16)
	if _, err := cryptorand.Read(data); err != nil {
		return "", err
	}
	return "review-" + fmt.Sprintf("%x", data), nil
}

func (directory *artifactHandle) readRegularUTF8(name string, limit int, requireContent bool, label string) ([]byte, error) {
	data, err := directory.readRegularFile(name, limit, requireContent, label)
	if err != nil {
		return nil, err
	}
	if !utf8.Valid(data) {
		return nil, fmt.Errorf("%w: %s must be valid UTF-8", ErrInvalidInput, label)
	}
	return data, nil
}

func readExternalRegularUTF8(path string, limit int, requireContent bool, label string) ([]byte, error) {
	data, err := readExternalRegularFile(path, limit, requireContent, label)
	if err != nil {
		return nil, err
	}
	if !utf8.Valid(data) {
		return nil, fmt.Errorf("%w: %s must be valid UTF-8", ErrInvalidInput, label)
	}
	return data, nil
}

func readExternalRegularFile(path string, limit int, requireContent bool, label string) ([]byte, error) {
	info, err := os.Lstat(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil, fmt.Errorf("%w: %s is missing", ErrInvalidInput, label)
	}
	if err != nil {
		return nil, operational("inspect "+label, err)
	}
	if !info.Mode().IsRegular() {
		return nil, fmt.Errorf("%w: %s must be a regular file", ErrInvalidInput, label)
	}
	if info.Size() > int64(limit) {
		return nil, fmt.Errorf("%w: %s exceeds %d bytes", ErrInvalidInput, label, limit)
	}
	file, err := os.Open(path)
	if err != nil {
		return nil, operational("open "+label, err)
	}
	defer file.Close()
	data, err := io.ReadAll(io.LimitReader(file, int64(limit)+1))
	if err != nil {
		return nil, operational("read "+label, err)
	}
	if len(data) > limit {
		return nil, fmt.Errorf("%w: %s exceeds %d bytes", ErrInvalidInput, label, limit)
	}
	if requireContent && strings.TrimSpace(string(data)) == "" {
		return nil, fmt.Errorf("%w: %s must not be empty", ErrInvalidInput, label)
	}
	return data, nil
}

func readCurrentDesignDocuments(repo repository.Repository, paths []string) ([]packetDesignDocument, error) {
	documents := []packetDesignDocument{}
	for _, path := range repo.DesignDocumentsForFiles(paths) {
		resolved, err := repo.Resolve(path)
		if err != nil {
			return nil, fmt.Errorf("%w: resolve mapped design document %q: %v", ErrInvalidInput, path, err)
		}
		data, err := readExternalRegularUTF8(resolved, maximumDesignBytes, true, "mapped design document "+path)
		if err != nil {
			return nil, err
		}
		documents = append(documents, packetDesignDocument{Path: path, Content: string(data), SHA256: sha256Hex(data)})
	}
	return documents, nil
}

func decodeStrict(data []byte, value any) error {
	if err := strictjson.Decode(data, value); err != nil {
		return fmt.Errorf("%w: parse JSON: %v", ErrArchitectureReview, err)
	}
	return nil
}

func operational(operation string, err error) error {
	if err == nil {
		return nil
	}
	return &OperationalError{Operation: operation, Err: err}
}
