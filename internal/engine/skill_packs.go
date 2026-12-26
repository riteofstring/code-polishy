package engine

import (
	"cmp"
	"encoding/json"
	"fmt"
	"net/url"
	"os"
	"slices"

	"github.com/riteofstring/code-polishy/internal/pack"
	"github.com/riteofstring/code-polishy/internal/policy"
	"github.com/riteofstring/code-polishy/internal/release"
	"github.com/riteofstring/code-polishy/internal/repository"
)

const skillPolicyNote = "Read each selected skill's verified entrypointPath directly, apply invocation as its mode/argument directive, run only returned scriptPaths, never invoke ambient skills by bare name, and do not re-enter or restart selected skills if already executing or delegated by one. You may also read an available skill's verified entrypointPath directly when the task matches its description."

type RepositorySkillsContext struct {
	Selected   []SelectedSkill  `json:"selected"`
	Available  []AvailableSkill `json:"available,omitempty"`
	PolicyNote string           `json:"policyNote"`
}

type SelectedSkill struct {
	Pack           string             `json:"pack"`
	Version        string             `json:"version"`
	TreeDigest     string             `json:"treeDigest"`
	Skill          string             `json:"skill"`
	Phase          string             `json:"phase"`
	Rules          []string           `json:"rules"`
	MatchReasons   []SkillMatchReason `json:"matchReasons"`
	Routing        string             `json:"routing"`
	Invocation     string             `json:"invocation"`
	EntrypointPath string             `json:"entrypointPath"`
	ScriptPaths    []string           `json:"scriptPaths"`
}

type SkillMatchReason struct {
	Kind  string `json:"kind"`
	Value string `json:"value"`
}

func (engine *Engine) skillPackRoot() (string, error) {
	if engine.SkillPackDataRoot != "" {
		return engine.SkillPackDataRoot, nil
	}
	return pack.SkillPackDataRoot()
}

func (engine *Engine) skillPackPolicyFindings() []policy.Finding {
	skills := engine.Repository.Config.Skills
	lock, present, err := release.ReadLock(engine.Repository.Root)
	if err != nil {
		if skills != nil && len(skills.Packs) > 0 {
			return []policy.Finding{skillPackFinding(release.LockFilename, "lock", fmt.Sprintf("cannot read %s: %v", release.LockFilename, err))}
		}
		return nil
	}
	lockedByName := lockedSkillPackMap(lock, present)
	if skills == nil {
		return orphanSkillPackFindings(lock.SkillPacks, nil)
	}
	findings, declared := declaredSkillPackFindings(skills.Packs, lockedByName)
	findings = append(findings, orphanSkillPackFindings(lock.SkillPacks, declared)...)
	return append(findings, skillReferenceFindings(skills, lockedByName)...)
}

func lockedSkillPackMap(lock release.Lock, present bool) map[string]release.SkillPackLock {
	locked := map[string]release.SkillPackLock{}
	if !present {
		return locked
	}
	for _, entry := range lock.SkillPacks {
		locked[entry.Name] = entry
	}
	return locked
}

func declaredSkillPackFindings(packs []policy.SkillPackPolicy, lockedByName map[string]release.SkillPackLock) ([]policy.Finding, map[string]policy.SkillPackPolicy) {
	findings := []policy.Finding{}
	declared := map[string]policy.SkillPackPolicy{}
	for _, entry := range packs {
		declared[entry.Name] = entry
		locked, ok := lockedByName[entry.Name]
		if !ok {
			findings = append(findings, skillPackFinding(policy.ConfigFilename, entry.Name, fmt.Sprintf("declared skill pack %q is missing from %s skillPacks", entry.Name, release.LockFilename)))
			continue
		}
		if finding := skillPackApprovalFinding(entry, locked); finding != nil {
			findings = append(findings, *finding)
		}
	}
	return findings, declared
}

func skillPackApprovalFinding(entry policy.SkillPackPolicy, locked release.SkillPackLock) *policy.Finding {
	if entry.Approval == nil {
		finding := skillPackFinding(policy.ConfigFilename, entry.Name, fmt.Sprintf("declared skill pack %q (%s) requires explicit owner approval in skills.packs[].approval", entry.Name, locked.Version))
		return &finding
	}
	if entry.Approval.Version != locked.Version {
		finding := skillPackFinding(policy.ConfigFilename, entry.Name, fmt.Sprintf("declared skill pack %q approval version %s does not match locked version %s", entry.Name, entry.Approval.Version, locked.Version))
		return &finding
	}
	return nil
}

func orphanSkillPackFindings(locked []release.SkillPackLock, declared map[string]policy.SkillPackPolicy) []policy.Finding {
	findings := []policy.Finding{}
	for _, entry := range locked {
		if _, ok := declared[entry.Name]; !ok {
			findings = append(findings, skillPackFinding(release.LockFilename, entry.Name, fmt.Sprintf("locked skill pack %q is not declared in .code-polishy.json skills.packs", entry.Name)))
		}
	}
	return findings
}

func skillReferenceFindings(skills *policy.SkillsPolicy, lockedByName map[string]release.SkillPackLock) []policy.Finding {
	findings := []policy.Finding{}
	if skills.Default != nil {
		if finding := validateSkillReference("skills.default", skills.Default.Pack, skills.Default.Skill, lockedByName); finding != nil {
			findings = append(findings, *finding)
		}
	}
	for _, rule := range skills.Rules {
		if finding := validateSkillReference("skills.rules."+rule.Name, rule.Pack, rule.Skill, lockedByName); finding != nil {
			findings = append(findings, *finding)
		}
	}
	return findings
}

func validateSkillReference(subject, packName, skillID string, lockedByName map[string]release.SkillPackLock) *policy.Finding {
	locked, ok := lockedByName[packName]
	if !ok {
		return nil
	}
	descriptor, found := findLockedSkill(locked, skillID)
	if !found {
		finding := skillPackFinding(policy.ConfigFilename, subject, fmt.Sprintf("skill %q is not declared in locked skill pack %q (%s)", skillID, packName, locked.Version))
		return &finding
	}
	if descriptor.CanInvokeSiblingSkills && !descriptor.SupportsRoutingControl {
		finding := skillPackFinding(policy.ConfigFilename, subject, fmt.Sprintf("skill %q in pack %q can invoke sibling skills but does not support direct-only routing control", skillID, packName))
		return &finding
	}
	return nil
}

func findLockedSkill(locked release.SkillPackLock, skillID string) (release.SkillDescriptor, bool) {
	for _, descriptor := range locked.Skills {
		if descriptor.ID == skillID {
			return descriptor, true
		}
	}
	return release.SkillDescriptor{}, false
}

func (engine *Engine) skillPackDoctorFindingsAndNotes() ([]policy.Finding, []string) {
	findings := engine.skillPackPolicyFindings()
	skills := engine.Repository.Config.Skills
	if skills == nil || len(skills.Packs) == 0 {
		return findings, nil
	}
	lock, present, err := release.ReadLock(engine.Repository.Root)
	if err != nil || !present {
		return findings, nil
	}
	dataRoot, err := engine.skillPackRoot()
	if err != nil {
		return findings, []string{fmt.Sprintf("skill packs: unverified (%v)", err)}
	}
	lockedByName := lockedSkillPackMap(lock, true)
	notes := []string{}
	for _, declared := range skills.Packs {
		locked, ok := approvedLockedSkillPack(declared, lockedByName)
		if !ok {
			continue
		}
		finding, note := verifyDoctorSkillPack(dataRoot, engine.Repository.Root, locked)
		if finding != nil {
			findings = append(findings, *finding)
		}
		if note != "" {
			notes = append(notes, note)
		}
	}
	return findings, notes
}

func approvedLockedSkillPack(declared policy.SkillPackPolicy, lockedByName map[string]release.SkillPackLock) (release.SkillPackLock, bool) {
	locked, ok := lockedByName[declared.Name]
	if !ok || declared.Approval == nil || declared.Approval.Version != locked.Version {
		return release.SkillPackLock{}, false
	}
	return locked, true
}

func verifyDoctorSkillPack(dataRoot, repoRoot string, locked release.SkillPackLock) (*policy.Finding, string) {
	target, err := pack.SkillPackInstalledRoot(dataRoot, repoRoot, locked.Name, locked.Version, locked.TreeDigest)
	if err != nil {
		finding := skillPackFinding(policy.ConfigFilename, locked.Name, err.Error())
		return &finding, ""
	}
	if _, err := os.Lstat(target); os.IsNotExist(err) {
		return nil, fmt.Sprintf("skill pack %s@%s (%s): unverified (not installed locally; run ./code-polishyw setup)", locked.Name, locked.Version, locked.TreeDigest)
	}
	if _, err := pack.VerifyInstalledSkillPack(dataRoot, repoRoot, locked); err != nil {
		finding := skillPackFinding(target, locked.Name, fmt.Sprintf("skill pack %s@%s verification failed: %v", locked.Name, locked.Version, err))
		return &finding, ""
	}
	return nil, fmt.Sprintf("skill pack %s@%s (%s): verified", locked.Name, locked.Version, locked.TreeDigest)
}

func (engine *Engine) skillPackReviewTable(mergeBase string) *Table {
	baseLocked := engine.readBaseLockedSkillPacks(mergeBase)
	currentLocked := engine.readCurrentLockedSkillPacks()
	if len(baseLocked) == 0 && len(currentLocked) == 0 {
		return nil
	}
	declared := declaredSkillPackMap(engine.Repository.Config.Skills)
	names := unionSortedSkillPackNames(baseLocked, currentLocked)
	rows := make([][]string, 0, len(names))
	for _, name := range names {
		rows = append(rows, skillPackDiffRow(name, baseLocked, currentLocked, declared))
	}
	return &Table{
		Title:   "SKILL PACK REVIEW",
		Columns: []string{"CHANGE", "PACK", "VERSION", "ARCHIVE HOST", "TREE DIGEST", "APPROVAL"},
		Rows:    rows,
	}
}

func (engine *Engine) readBaseLockedSkillPacks(mergeBase string) map[string]release.SkillPackLock {
	baseLocked := map[string]release.SkillPackLock{}
	baseData, present, err := engine.Repository.ReadRegularFileAtLimit(mergeBase, release.LockFilename, release.MaximumLockBytes)
	if err != nil || !present {
		return baseLocked
	}
	var baseLock release.Lock
	if err := json.Unmarshal(baseData, &baseLock); err != nil {
		return baseLocked
	}
	return lockedSkillPackMap(baseLock, true)
}

func (engine *Engine) readCurrentLockedSkillPacks() map[string]release.SkillPackLock {
	lock, present, err := release.ReadLock(engine.Repository.Root)
	if err != nil || !present {
		return map[string]release.SkillPackLock{}
	}
	return lockedSkillPackMap(lock, true)
}

func declaredSkillPackMap(skills *policy.SkillsPolicy) map[string]policy.SkillPackPolicy {
	declared := map[string]policy.SkillPackPolicy{}
	if skills == nil {
		return declared
	}
	for _, entry := range skills.Packs {
		declared[entry.Name] = entry
	}
	return declared
}

func unionSortedSkillPackNames(left, right map[string]release.SkillPackLock) []string {
	names := make([]string, 0, len(left)+len(right))
	for name := range left {
		names = append(names, name)
	}
	for name := range right {
		if _, ok := left[name]; !ok {
			names = append(names, name)
		}
	}
	slices.Sort(names)
	return names
}

func skillPackDiffRow(name string, baseLocked, currentLocked map[string]release.SkillPackLock, declared map[string]policy.SkillPackPolicy) []string {
	before, hadBefore := baseLocked[name]
	after, hasAfter := currentLocked[name]
	switch {
	case !hadBefore && hasAfter:
		return skillPackReviewRow("added", after, declared[name])
	case hadBefore && !hasAfter:
		return []string{"removed", before.Name, before.Version, archiveURLHost(before.Archive.URL), before.TreeDigest, "removed"}
	case skillPackLockChanged(before, after):
		return skillPackReviewRow("updated", after, declared[name])
	default:
		return skillPackReviewRow("unchanged", after, declared[name])
	}
}

func skillPackLockChanged(before, after release.SkillPackLock) bool {
	return before.Version != after.Version || before.TreeDigest != after.TreeDigest ||
		before.Archive.URL != after.Archive.URL || before.Archive.SHA256 != after.Archive.SHA256
}

func skillPackReviewRow(change string, locked release.SkillPackLock, cfg policy.SkillPackPolicy) []string {
	approval := "missing"
	if cfg.Name == locked.Name && cfg.Approval != nil {
		if cfg.Approval.Version == locked.Version {
			approval = "approved by " + cfg.Approval.ApprovedBy
		} else {
			approval = fmt.Sprintf("mismatch (approved %s)", cfg.Approval.Version)
		}
	}
	return []string{change, locked.Name, locked.Version, archiveURLHost(locked.Archive.URL), locked.TreeDigest, approval}
}

func archiveURLHost(raw string) string {
	parsed, err := url.Parse(raw)
	if err != nil || parsed.Host == "" {
		return raw
	}
	return parsed.Host
}

type matchedSkillCandidate struct {
	pack      string
	skill     string
	phase     string
	order     int
	isDefault bool
	rules     []string
	reasons   []SkillMatchReason
	ruleOrder int
}

func (engine *Engine) resolveSkillContext(selection repository.Selection) (*RepositorySkillsContext, []policy.Finding) {
	skills := engine.Repository.Config.Skills
	if skills == nil || len(skills.Packs) == 0 {
		return nil, nil
	}
	matched := engine.collectMatchedSkills(skills, selection)
	if len(matched) == 0 {
		available := engine.collectAvailableSkills(skills, nil, map[string]pack.VerifiedSkillPack{})
		return &RepositorySkillsContext{Selected: []SelectedSkill{}, Available: available, PolicyNote: skillPolicyNote}, nil
	}
	return engine.verifyAndBuildSelectedSkills(mergeMatchedSkills(matched))
}

func (engine *Engine) collectMatchedSkills(skills *policy.SkillsPolicy, selection repository.Selection) []*matchedSkillCandidate {
	candidatePaths := selection.Candidate.Paths()
	pathOwners, activeModules := engine.skillSelectionModules(candidatePaths, selection.Requested.Modules)
	matched := []*matchedSkillCandidate{}
	superseded := false
	for index, rule := range skills.Rules {
		reasons := matchSkillRule(rule, candidatePaths, pathOwners, activeModules)
		if len(reasons) == 0 {
			continue
		}
		if rule.SupersedesDefault {
			superseded = true
		}
		matched = append(matched, &matchedSkillCandidate{
			pack: rule.Pack, skill: rule.Skill, phase: rule.Phase, order: policy.SkillPhaseOrder(rule.Phase),
			rules: []string{rule.Name}, reasons: reasons, ruleOrder: index,
		})
	}
	if defaultCandidate := engine.defaultSkillCandidate(skills, selection, candidatePaths, superseded); defaultCandidate != nil {
		matched = append(matched, defaultCandidate)
	}
	return matched
}

func (engine *Engine) skillSelectionModules(candidatePaths, requestedModules []string) (map[string][]string, map[string]bool) {
	pathOwners := make(map[string][]string, len(candidatePaths))
	activeModules := map[string]bool{}
	for _, module := range requestedModules {
		activeModules[module] = true
	}
	for _, p := range candidatePaths {
		owners := engine.Repository.OwnerModuleNames(p)
		pathOwners[p] = owners
		for _, owner := range owners {
			activeModules[owner] = true
		}
	}
	return pathOwners, activeModules
}

func (engine *Engine) defaultSkillCandidate(skills *policy.SkillsPolicy, selection repository.Selection, candidatePaths []string, superseded bool) *matchedSkillCandidate {
	if skills.Default == nil || superseded {
		return nil
	}
	applyDefault := len(selection.Requested.Modules) > 0
	if !applyDefault && len(candidatePaths) > 0 {
		applyDefault = !engine.Repository.ClassifyDocumentationCandidate(selection).Ordinary
	}
	if !applyDefault {
		return nil
	}
	return &matchedSkillCandidate{
		pack: skills.Default.Pack, skill: skills.Default.Skill, phase: skills.Default.Phase,
		order: policy.SkillPhaseOrder(skills.Default.Phase), isDefault: true,
		rules: []string{"default"}, reasons: []SkillMatchReason{{Kind: "default", Value: "default"}}, ruleOrder: -1,
	}
}

func mergeMatchedSkills(matched []*matchedSkillCandidate) []*matchedSkillCandidate {
	slices.SortFunc(matched, compareMatchedSkills)
	merged := []*matchedSkillCandidate{}
	byKey := map[string]*matchedSkillCandidate{}
	for _, item := range matched {
		key := item.pack + "\x00" + item.skill
		if existing, ok := byKey[key]; ok {
			existing.rules = append(existing.rules, item.rules...)
			existing.reasons = appendUniqueReasons(existing.reasons, item.reasons)
			continue
		}
		byKey[key] = item
		merged = append(merged, item)
	}
	return merged
}

func compareMatchedSkills(a, b *matchedSkillCandidate) int {
	if c := cmp.Compare(a.order, b.order); c != 0 {
		return c
	}
	if a.isDefault != b.isDefault {
		if a.isDefault {
			return -1
		}
		return 1
	}
	return cmp.Compare(a.ruleOrder, b.ruleOrder)
}

func appendUniqueReasons(existing, incoming []SkillMatchReason) []SkillMatchReason {
	for _, reason := range incoming {
		if !slices.Contains(existing, reason) {
			existing = append(existing, reason)
		}
	}
	return existing
}

func matchSkillRule(rule policy.SkillRulePolicy, candidatePaths []string, pathOwners map[string][]string, activeModules map[string]bool) []SkillMatchReason {
	hasModules := len(rule.When.Modules) > 0
	hasPaths := len(rule.When.Paths) > 0
	switch {
	case hasModules && !hasPaths:
		return matchSkillModulesOnly(rule.When.Modules, activeModules)
	case !hasModules && hasPaths:
		return matchSkillPathsOnly(rule.When.Paths, candidatePaths)
	case hasModules && hasPaths:
		return matchSkillModulesAndPaths(rule.When.Modules, rule.When.Paths, candidatePaths, pathOwners)
	default:
		return nil
	}
}

func matchSkillModulesOnly(modules []string, activeModules map[string]bool) []SkillMatchReason {
	reasons := []SkillMatchReason{}
	for _, module := range modules {
		if activeModules[module] {
			reasons = append(reasons, SkillMatchReason{Kind: "module", Value: module})
		}
	}
	return reasons
}

func matchSkillPathsOnly(patterns, candidatePaths []string) []SkillMatchReason {
	reasons := []SkillMatchReason{}
	for _, pattern := range patterns {
		if slices.ContainsFunc(candidatePaths, func(p string) bool { return policy.MatchesAny(p, []string{pattern}) }) {
			reasons = append(reasons, SkillMatchReason{Kind: "path", Value: pattern})
		}
	}
	return reasons
}

func matchSkillModulesAndPaths(modules, patterns, candidatePaths []string, pathOwners map[string][]string) []SkillMatchReason {
	reasons := []SkillMatchReason{}
	for _, p := range candidatePaths {
		hitMod := firstMatchingModule(modules, pathOwners[p])
		if hitMod == "" {
			continue
		}
		for _, pattern := range patterns {
			if policy.MatchesAny(p, []string{pattern}) {
				reasons = appendUniqueReasons(reasons, []SkillMatchReason{
					{Kind: "module", Value: hitMod},
					{Kind: "path", Value: pattern},
				})
			}
		}
	}
	return reasons
}

func firstMatchingModule(modules, owners []string) string {
	for _, module := range modules {
		if slices.Contains(owners, module) {
			return module
		}
	}
	return ""
}

func (engine *Engine) verifyAndBuildSelectedSkills(merged []*matchedSkillCandidate) (*RepositorySkillsContext, []policy.Finding) {
	lock, present, err := release.ReadLock(engine.Repository.Root)
	if err != nil {
		return nil, []policy.Finding{skillPackFinding(release.LockFilename, "lock", fmt.Sprintf("cannot read %s: %v", release.LockFilename, err))}
	}
	dataRoot, err := engine.skillPackRoot()
	if err != nil {
		return nil, []policy.Finding{skillPackFinding(policy.ConfigFilename, "skills", fmt.Sprintf("resolve skill pack store root: %v", err))}
	}
	lockedByName := lockedSkillPackMap(lock, present)
	declaredByName := declaredSkillPackMap(engine.Repository.Config.Skills)
	verifiedPacks := map[string]pack.VerifiedSkillPack{}
	findings := []policy.Finding{}
	selected := make([]SelectedSkill, 0, len(merged))

	for _, item := range merged {
		entry, finding := engine.buildVerifiedSelectedSkill(item, dataRoot, lockedByName, declaredByName, verifiedPacks)
		if finding != nil {
			findings = append(findings, *finding)
			continue
		}
		selected = append(selected, entry)
	}
	if len(findings) > 0 {
		return nil, findings
	}
	available := engine.collectAvailableSkills(engine.Repository.Config.Skills, selected, verifiedPacks)
	return &RepositorySkillsContext{Selected: selected, Available: available, PolicyNote: skillPolicyNote}, nil
}

func (engine *Engine) buildVerifiedSelectedSkill(
	item *matchedSkillCandidate,
	dataRoot string,
	lockedByName map[string]release.SkillPackLock,
	declaredByName map[string]policy.SkillPackPolicy,
	verifiedPacks map[string]pack.VerifiedSkillPack,
) (SelectedSkill, *policy.Finding) {
	locked, descriptor, finding := resolveApprovedSkillDescriptor(item, lockedByName, declaredByName)
	if finding != nil {
		return SelectedSkill{}, finding
	}
	verified, finding := engine.ensureVerifiedSelectedPack(dataRoot, locked, verifiedPacks)
	if finding != nil {
		return SelectedSkill{}, finding
	}
	entrypointPath, scriptPaths, ok := verified.SkillPaths(item.skill)
	if !ok {
		f := skillPackFinding(verified.Root, item.pack, fmt.Sprintf("selected skill %q is missing from verified pack %s@%s", item.skill, locked.Name, locked.Version))
		return SelectedSkill{}, &f
	}
	return SelectedSkill{
		Pack: locked.Name, Version: locked.Version, TreeDigest: locked.TreeDigest,
		Skill: item.skill, Phase: item.phase, Rules: item.rules, MatchReasons: item.reasons,
		Routing: policy.SkillRoutingDirectOnly, Invocation: descriptor.DirectInvocation,
		EntrypointPath: entrypointPath, ScriptPaths: scriptPaths,
	}, nil
}

func resolveApprovedSkillDescriptor(
	item *matchedSkillCandidate,
	lockedByName map[string]release.SkillPackLock,
	declaredByName map[string]policy.SkillPackPolicy,
) (release.SkillPackLock, release.SkillDescriptor, *policy.Finding) {
	locked, ok := lockedByName[item.pack]
	if !ok {
		f := skillPackFinding(release.LockFilename, item.pack, fmt.Sprintf("selected skill pack %q is not locked in %s", item.pack, release.LockFilename))
		return release.SkillPackLock{}, release.SkillDescriptor{}, &f
	}
	declared := declaredByName[item.pack]
	if declared.Approval == nil || declared.Approval.Version != locked.Version {
		f := skillPackFinding(policy.ConfigFilename, item.pack, fmt.Sprintf("selected skill pack %q (%s) lacks matching owner approval in .code-polishy.json skills.packs[].approval", item.pack, locked.Version))
		return release.SkillPackLock{}, release.SkillDescriptor{}, &f
	}
	descriptor, found := findLockedSkill(locked, item.skill)
	if !found {
		f := skillPackFinding(policy.ConfigFilename, item.pack, fmt.Sprintf("selected skill %q is not declared in locked pack %q (%s)", item.skill, item.pack, locked.Version))
		return release.SkillPackLock{}, release.SkillDescriptor{}, &f
	}
	if descriptor.CanInvokeSiblingSkills && !descriptor.SupportsRoutingControl {
		f := skillPackFinding(policy.ConfigFilename, item.pack, fmt.Sprintf("selected skill %q in pack %q does not support direct-only routing", item.skill, item.pack))
		return release.SkillPackLock{}, release.SkillDescriptor{}, &f
	}
	return locked, descriptor, nil
}

func (engine *Engine) ensureVerifiedSelectedPack(dataRoot string, locked release.SkillPackLock, cache map[string]pack.VerifiedSkillPack) (pack.VerifiedSkillPack, *policy.Finding) {
	if verified, ok := cache[locked.Name]; ok {
		return verified, nil
	}
	verified, err := pack.VerifyInstalledSkillPack(dataRoot, engine.Repository.Root, locked)
	if err != nil {
		f := skillPackFinding(policy.ConfigFilename, locked.Name, fmt.Sprintf("selected skill pack %s@%s is not installed or failed verification (%v); run ./code-polishyw setup", locked.Name, locked.Version, err))
		return pack.VerifiedSkillPack{}, &f
	}
	cache[locked.Name] = verified
	return verified, nil
}

func skillPackFinding(path, subject, message string) policy.Finding {
	return policy.Finding{
		Check:   "policy.skillPack",
		Path:    path,
		Subject: subject,
		Message: message,
	}
}
