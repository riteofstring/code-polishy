package engine

import (
	"cmp"
	"io"
	"os"
	"slices"
	"strings"

	"github.com/riteofstring/code-polishy/internal/pack"
	"github.com/riteofstring/code-polishy/internal/policy"
	"github.com/riteofstring/code-polishy/internal/release"
)

const (
	maximumSkillFrontmatterBytes = 8 << 10
	maximumSkillDescriptionChars = 240
)

type AvailableSkill struct {
	Pack           string   `json:"pack"`
	Version        string   `json:"version"`
	TreeDigest     string   `json:"treeDigest"`
	Skill          string   `json:"skill"`
	Description    string   `json:"description,omitempty"`
	Routing        string   `json:"routing"`
	Invocation     string   `json:"invocation"`
	EntrypointPath string   `json:"entrypointPath"`
	ScriptPaths    []string `json:"scriptPaths"`
}

func (engine *Engine) collectAvailableSkills(
	skills *policy.SkillsPolicy,
	selected []SelectedSkill,
	verifiedPacks map[string]pack.VerifiedSkillPack,
) []AvailableSkill {
	if skills == nil || len(skills.Packs) == 0 {
		return nil
	}
	lock, present, err := release.ReadLock(engine.Repository.Root)
	if err != nil || !present {
		return nil
	}
	dataRoot, err := engine.skillPackRoot()
	if err != nil {
		return nil
	}
	lockedByName := lockedSkillPackMap(lock, true)
	selectedKeys := selectedSkillKeySet(selected)
	available := []AvailableSkill{}
	for _, declared := range skills.Packs {
		locked, ok := approvedLockedSkillPack(declared, lockedByName)
		if !ok {
			continue
		}
		verified, ok := verifyOptionalAvailablePack(dataRoot, engine.Repository.Root, locked, verifiedPacks)
		if !ok {
			continue
		}
		available = appendPackAvailableSkills(available, locked, verified, selectedKeys)
	}
	slices.SortFunc(available, func(left, right AvailableSkill) int {
		if c := cmp.Compare(left.Pack, right.Pack); c != 0 {
			return c
		}
		return cmp.Compare(left.Skill, right.Skill)
	})
	return available
}

func selectedSkillKeySet(selected []SelectedSkill) map[string]bool {
	keys := make(map[string]bool, len(selected))
	for _, item := range selected {
		keys[item.Pack+"/"+item.Skill] = true
	}
	return keys
}

func verifyOptionalAvailablePack(
	dataRoot, repoRoot string,
	locked release.SkillPackLock,
	cache map[string]pack.VerifiedSkillPack,
) (pack.VerifiedSkillPack, bool) {
	if verified, ok := cache[locked.Name]; ok {
		return verified, true
	}
	verified, err := pack.VerifyInstalledSkillPack(dataRoot, repoRoot, locked)
	if err != nil {
		return pack.VerifiedSkillPack{}, false
	}
	if cache != nil {
		cache[locked.Name] = verified
	}
	return verified, true
}

func appendPackAvailableSkills(
	available []AvailableSkill,
	locked release.SkillPackLock,
	verified pack.VerifiedSkillPack,
	selectedKeys map[string]bool,
) []AvailableSkill {
	for _, descriptor := range locked.Skills {
		if selectedKeys[locked.Name+"/"+descriptor.ID] {
			continue
		}
		if descriptor.CanInvokeSiblingSkills && !descriptor.SupportsRoutingControl {
			continue
		}
		entrypointPath, scriptPaths, ok := verified.SkillPaths(descriptor.ID)
		if !ok {
			continue
		}
		available = append(available, AvailableSkill{
			Pack:           locked.Name,
			Version:        locked.Version,
			TreeDigest:     locked.TreeDigest,
			Skill:          descriptor.ID,
			Description:    readSkillDescription(entrypointPath),
			Routing:        policy.SkillRoutingDirectOnly,
			Invocation:     descriptor.DirectInvocation,
			EntrypointPath: entrypointPath,
			ScriptPaths:    scriptPaths,
		})
	}
	return available
}

func readSkillDescription(entrypointPath string) string {
	file, err := os.Open(entrypointPath)
	if err != nil {
		return ""
	}
	defer file.Close()
	data, err := io.ReadAll(io.LimitReader(file, maximumSkillFrontmatterBytes))
	if err != nil {
		return ""
	}
	return parseFrontmatterDescription(string(data))
}

func parseFrontmatterDescription(content string) string {
	lines := strings.Split(strings.ReplaceAll(content, "\r\n", "\n"), "\n")
	if len(lines) < 3 || strings.TrimSpace(lines[0]) != "---" {
		return ""
	}
	for index := 1; index < len(lines); index++ {
		trimmed := strings.TrimSpace(lines[index])
		if trimmed == "---" || trimmed == "..." {
			return ""
		}
		if !strings.HasPrefix(lines[index], "description:") {
			continue
		}
		raw := collectFrontmatterValue(lines, index)
		return boundSkillDescription(raw)
	}
	return ""
}

func collectFrontmatterValue(lines []string, start int) string {
	first := strings.TrimSpace(strings.TrimPrefix(lines[start], "description:"))
	if first != "" && !isBlockScalarIndicator(first) {
		return stripMatchingQuotes(first)
	}
	parts := []string{}
	for index := start + 1; index < len(lines); index++ {
		if !isIndentedFrontmatterLine(lines[index]) {
			break
		}
		if text := strings.TrimSpace(lines[index]); text != "" {
			parts = append(parts, text)
		}
	}
	return stripMatchingQuotes(strings.Join(parts, " "))
}

func isBlockScalarIndicator(value string) bool {
	return value == ">" || value == "|" || value == ">-" || value == "|-"
}

func isIndentedFrontmatterLine(line string) bool {
	trimmed := strings.TrimSpace(line)
	if trimmed == "---" || trimmed == "..." {
		return false
	}
	return len(line) == 0 || line[0] == ' ' || line[0] == '\t'
}

func stripMatchingQuotes(value string) string {
	if len(value) >= 2 {
		if (value[0] == '"' && value[len(value)-1] == '"') || (value[0] == '\'' && value[len(value)-1] == '\'') {
			return value[1 : len(value)-1]
		}
	}
	return value
}

func boundSkillDescription(raw string) string {
	collapsed := strings.Join(strings.Fields(raw), " ")
	if collapsed == "" {
		return ""
	}
	runes := []rune(collapsed)
	if len(runes) <= maximumSkillDescriptionChars {
		return collapsed
	}
	return strings.TrimSpace(string(runes[:maximumSkillDescriptionChars-1])) + "…"
}
