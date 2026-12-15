package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/riteofstring/code-polishy/internal/pack"
	"github.com/riteofstring/code-polishy/internal/policy"
	"github.com/riteofstring/code-polishy/internal/release"
)

func handleSkillPackMeta(invocation invocation) int {
	if len(invocation.arguments) == 0 {
		return commandUsageError("skill-pack", "skill-pack requires inspect, lock, or setup")
	}
	switch invocation.arguments[0] {
	case "inspect":
		return handleSkillPackInspect(invocation, invocation.arguments[1:])
	case "lock":
		return handleSkillPackLock(invocation, invocation.arguments[1:])
	case "setup":
		return handleSkillPackSetup(invocation, invocation.arguments[1:])
	default:
		return commandUsageError("skill-pack", "unknown skill-pack action "+invocation.arguments[0])
	}
}

type skillPackInspectOptions struct {
	archiveURL string
	archiveSHA string
	sourceDir  string
	outputDir  string
	format     string
}

func parseSkillPackInspectOptions(arguments []string) (skillPackInspectOptions, error) {
	flags := flag.NewFlagSet("skill-pack inspect", flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	var options skillPackInspectOptions
	flags.StringVar(&options.archiveURL, "url", "", "HTTPS .zip URL of skill pack archive")
	flags.StringVar(&options.archiveSHA, "sha256", "", "expected SHA-256 of skill pack archive")
	flags.StringVar(&options.sourceDir, "source", "", "local directory containing skill-pack.json")
	flags.StringVar(&options.outputDir, "output-dir", "", "new private directory to extract verified files for audit")
	flags.StringVar(&options.format, "format", "human", "output format: human or json")
	if err := flags.Parse(arguments); err != nil || flags.NArg() != 0 {
		return skillPackInspectOptions{}, errors.New("skill-pack inspect accepts (--url URL --sha256 DIGEST | --source PATH) [--output-dir DIR] [--format human|json]")
	}
	if options.format != "human" && options.format != "json" {
		return skillPackInspectOptions{}, errors.New("skill-pack inspect --format must be human or json")
	}
	hasRemote := options.archiveURL != "" || options.archiveSHA != ""
	hasSource := options.sourceDir != ""
	if hasRemote == hasSource {
		return skillPackInspectOptions{}, errors.New("skill-pack inspect requires either --url and --sha256, or --source")
	}
	if hasRemote && (options.archiveURL == "" || options.archiveSHA == "") {
		return skillPackInspectOptions{}, errors.New("skill-pack inspect --url requires --sha256")
	}
	return options, nil
}

func handleSkillPackInspect(invocation invocation, arguments []string) int {
	options, err := parseSkillPackInspectOptions(arguments)
	if err != nil {
		return commandUsageError("skill-pack", err.Error())
	}
	inspection, err := runSkillPackInspect(invocation, options)
	if err != nil {
		return operationalError(err)
	}
	if options.format == "json" {
		encoded, err := json.MarshalIndent(inspection, "", "  ")
		if err != nil {
			return operationalError(err)
		}
		fmt.Println(string(encoded))
		return 0
	}
	printSkillInspectionHuman(os.Stdout, inspection)
	return 0
}

func runSkillPackInspect(invocation invocation, options skillPackInspectOptions) (pack.SkillInspection, error) {
	if options.sourceDir != "" {
		return pack.InspectSkillSource(options.sourceDir, options.outputDir, invocation.repoRoot)
	}
	inspection, _, err := pack.InspectSkillArchive(context.Background(), nil, options.archiveURL, options.archiveSHA, options.outputDir, invocation.repoRoot)
	return inspection, err
}

func printSkillInspectionHuman(output io.Writer, inspection pack.SkillInspection) {
	fmt.Fprintf(output, "SKILL PACK: %s %s\n", inspection.Manifest.Name, inspection.Manifest.Version)
	fmt.Fprintf(output, "TREE DIGEST: %s\n", inspection.TreeDigest)
	if inspection.ArchiveSize > 0 {
		fmt.Fprintf(output, "ARCHIVE SIZE: %d bytes\n", inspection.ArchiveSize)
	}
	for _, skill := range inspection.Manifest.Skills {
		fmt.Fprintf(output, "SKILL: %s entrypoint=%s directInvocation=%q canInvokeSiblingSkills=%t supportsRoutingControl=%t\n",
			skill.ID, skill.Entrypoint, skill.DirectInvocation, skill.CanInvokeSiblingSkills, skill.SupportsRoutingControl)
	}
	fmt.Fprintf(output, "FILES (%d):\n", len(inspection.Files))
	for _, file := range inspection.Files {
		fmt.Fprintf(output, "  %s\n", file)
	}
	fmt.Fprintf(output, "SCRIPTS (%d):\n", len(inspection.Scripts))
	for _, script := range inspection.Scripts {
		fmt.Fprintf(output, "  %s\n", script)
	}
	if inspection.OutputDir != "" {
		fmt.Fprintf(output, "INSPECTION DIR: %s\n", inspection.OutputDir)
	}
}

type skillPackLockOptions struct {
	archiveURL string
	archiveSHA string
	presetName string
}

func parseSkillPackLockOptions(arguments []string) (skillPackLockOptions, error) {
	flags := flag.NewFlagSet("skill-pack lock", flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	var options skillPackLockOptions
	flags.StringVar(&options.archiveURL, "url", "", "HTTPS .zip URL of skill pack archive")
	flags.StringVar(&options.archiveSHA, "sha256", "", "expected SHA-256 of skill pack archive")
	flags.StringVar(&options.presetName, "preset", "", "release-shipped skill preset name")
	if err := flags.Parse(arguments); err != nil || flags.NArg() != 0 {
		return skillPackLockOptions{}, errors.New("skill-pack lock accepts (--url URL --sha256 DIGEST | --preset NAME)")
	}
	hasRemote := options.archiveURL != "" || options.archiveSHA != ""
	hasPreset := options.presetName != ""
	if hasRemote == hasPreset {
		return skillPackLockOptions{}, errors.New("skill-pack lock requires either --url and --sha256, or --preset NAME")
	}
	if hasRemote && (options.archiveURL == "" || options.archiveSHA == "") {
		return skillPackLockOptions{}, errors.New("skill-pack lock --url requires --sha256")
	}
	return options, nil
}

func handleSkillPackLock(invocation invocation, arguments []string) int {
	options, err := parseSkillPackLockOptions(arguments)
	if err != nil {
		return commandUsageError("skill-pack", err.Error())
	}
	entry, err := resolveSkillPackLockEntry(invocation, options)
	if err != nil {
		return operationalError(err)
	}
	if err := upsertRepositorySkillPackLock(invocation.repoRoot, entry); err != nil {
		return operationalError(err)
	}
	fmt.Printf("Locked skill pack %s %s (%s) in %s\n", entry.Name, entry.Version, entry.TreeDigest, release.LockFilename)
	return 0
}

func resolveSkillPackLockEntry(invocation invocation, options skillPackLockOptions) (release.SkillPackLock, error) {
	if options.presetName != "" {
		catalog, err := release.ReadAuthenticatedSkillPresets(invocation.repoRoot, invocation.policyRoot)
		if err != nil {
			return release.SkillPackLock{}, err
		}
		preset, err := release.FindSkillPreset(catalog, options.presetName)
		if err != nil {
			return release.SkillPackLock{}, err
		}
		return preset.Lock, nil
	}
	_, lockEntry, err := pack.InspectSkillArchive(context.Background(), nil, options.archiveURL, options.archiveSHA, "", invocation.repoRoot)
	return lockEntry, err
}

func upsertRepositorySkillPackLock(repoRoot string, entry release.SkillPackLock) error {
	unlock, err := release.LockRepository(repoRoot)
	if err != nil {
		return err
	}
	defer unlock()
	lock, present, err := release.ReadLock(repoRoot)
	if err != nil {
		return err
	}
	if !present {
		return fmt.Errorf("%s is required before locking skill packs", release.LockFilename)
	}
	lock.SkillPacks = upsertSkillPackEntry(lock.SkillPacks, entry)
	return release.WriteLock(repoRoot, lock)
}

func upsertSkillPackEntry(existing []release.SkillPackLock, entry release.SkillPackLock) []release.SkillPackLock {
	updated := make([]release.SkillPackLock, 0, len(existing)+1)
	replaced := false
	for _, item := range existing {
		if item.Name == entry.Name {
			updated = append(updated, entry)
			replaced = true
		} else {
			updated = append(updated, item)
		}
	}
	if !replaced {
		updated = append(updated, entry)
	}
	return release.CanonicalizeSkillPacks(updated)
}

func handleSkillPackSetup(invocation invocation, arguments []string) int {
	flags := flag.NewFlagSet("skill-pack setup", flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	offline := flags.Bool("offline", false, "verify pre-installed packs without downloading")
	if err := flags.Parse(arguments); err != nil || flags.NArg() != 0 {
		return commandUsageError("skill-pack", "skill-pack setup accepts only --offline")
	}
	if err := runSkillPackSetup(invocation, *offline); err != nil {
		return operationalError(err)
	}
	return 0
}

func runSkillPackSetup(invocation invocation, offline bool) error {
	lock, present, err := release.ReadLock(invocation.repoRoot)
	if err != nil || !present || len(lock.SkillPacks) == 0 {
		return err
	}
	if err := requireLockedSkillPackApprovals(invocation.repoRoot, invocation.configPath, lock.SkillPacks); err != nil {
		return err
	}
	dataRoot, err := pack.SkillPackDataRoot()
	if err != nil {
		return err
	}
	for _, locked := range lock.SkillPacks {
		if err := setupOneSkillPack(dataRoot, invocation.repoRoot, locked, offline); err != nil {
			return err
		}
	}
	return nil
}

func requireLockedSkillPackApprovals(repoRoot, configPath string, locked []release.SkillPackLock) error {
	declaredPacks, err := policy.ReadSkillPackApprovals(repoRoot, configPath)
	if err != nil {
		return err
	}
	declaredByName := map[string]policy.SkillPackPolicy{}
	for _, entry := range declaredPacks {
		declaredByName[entry.Name] = entry
	}
	for _, item := range locked {
		declared, ok := declaredByName[item.Name]
		if !ok || declared.Approval == nil {
			return fmt.Errorf("locked skill pack %s@%s lacks explicit owner approval in .code-polishy.json skills.packs[].approval", item.Name, item.Version)
		}
		if declared.Approval.Version != item.Version {
			return fmt.Errorf("locked skill pack %s@%s does not match approved version %s in .code-polishy.json", item.Name, item.Version, declared.Approval.Version)
		}
	}
	return nil
}

func setupOneSkillPack(dataRoot, repoRoot string, locked release.SkillPackLock, offline bool) error {
	if !offline {
		verified, err := pack.InstallSkillPackFromArchive(context.Background(), nil, dataRoot, repoRoot, locked)
		if err != nil {
			return err
		}
		fmt.Printf("Ready skill pack %s %s (%s) at %s\n", locked.Name, locked.Version, locked.TreeDigest, strings.TrimSpace(verified.Root))
		return nil
	}
	target, err := pack.SkillPackInstalledRoot(dataRoot, repoRoot, locked.Name, locked.Version, locked.TreeDigest)
	if err != nil {
		return err
	}
	if _, err := os.Lstat(target); errors.Is(err, os.ErrNotExist) {
		fmt.Fprintf(os.Stderr, "warning: skill pack %s@%s (%s) is not installed locally (offline mode skipped download)\n", locked.Name, locked.Version, locked.TreeDigest)
		return nil
	}
	if _, err := pack.VerifyInstalledSkillPack(dataRoot, repoRoot, locked); err != nil {
		return fmt.Errorf("installed skill pack at %s is corrupt (%w); safely remove that read-only directory and re-run ./code-polishyw setup", target, err)
	}
	fmt.Printf("Verified skill pack %s %s (%s)\n", locked.Name, locked.Version, locked.TreeDigest)
	return nil
}
