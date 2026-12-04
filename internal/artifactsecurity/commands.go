package artifactsecurity

import (
	"strings"

	"github.com/riteofstring/code-polishy/internal/policy"
	"github.com/riteofstring/code-polishy/internal/release"
	"github.com/riteofstring/code-polishy/internal/repository"
	"github.com/riteofstring/code-polishy/internal/strictjson"
)

const governedDockerCommandPrefix = "artifact-security-docker-"

func PreparationCommands(repo repository.Repository) []policy.Command {
	if len(repo.Config.SupplyChain.ArtifactSecurity.Targets) == 0 {
		return nil
	}
	commands := []policy.Command{
		plannedDockerCommand("endpoint"),
		plannedDockerCommand("preflight"),
		plannedDockerCommand("platform"),
		plannedDockerCommand("pull-source"),
		plannedDockerCommand("verify-source"),
		plannedDockerCommand("build-scanner"),
	}
	commands = appendScannerCommands(commands, "scanner-version")
	return appendScannerCommands(commands, "database-download")
}

func ScanCommands(repo repository.Repository) []policy.Command {
	targets := repo.Config.SupplyChain.ArtifactSecurity.Targets
	if len(targets) == 0 {
		return nil
	}
	commands := []policy.Command{
		plannedDockerCommand("scanner-inspect"),
		plannedDockerCommand("scanner-save"),
	}
	commands = appendScannerCommands(commands, "scanner-self-observed")
	if scannerHasOpenVEX(repo) {
		commands = appendScannerCommands(commands, "scanner-self-enforced")
	}
	commands = appendScannerCommands(commands, "scanner-self-sbom")
	for _, target := range targets {
		prefix := "target-" + target.Name + "-"
		switch target.Mode {
		case "dockerfile":
			commands = append(commands,
				plannedDockerCommand(prefix+"build"),
				plannedDockerCommand(prefix+"inspect"),
				plannedDockerCommand(prefix+"save"),
			)
		case "command":
			producer := *target.Producer
			commands = append(commands, policy.Command{
				Name: "artifact-security-producer-" + target.Name, Argv: append([]string{}, producer.Argv...), Cwd: producer.Cwd,
				Environment:          append([]string{}, producer.Environment...),
				EnvironmentOverrides: []string{"CODE_POLISHY_ARTIFACT_OUTPUT=${artifact-output}"},
				ExclusiveResources:   []string{"artifact-security"}, TimeoutSeconds: producer.TimeoutSeconds,
			})
		}
		commands = appendScannerCommands(commands, prefix+"observed")
		if target.OpenVEX != "" && targetHasOpenVEX(repo, target.OpenVEX) {
			commands = appendScannerCommands(commands, prefix+"enforced")
		}
		commands = appendScannerCommands(commands, prefix+"sbom")
		if target.Mode == "dockerfile" {
			commands = append(commands, plannedDockerCleanupCommand(prefix+"remove"))
		}
	}
	return append(commands, plannedDockerCleanupCommand("remove-scanner"))
}

func appendScannerCommands(commands []policy.Command, operation string) []policy.Command {
	return append(commands,
		plannedDockerCommand(operation+"-create"),
		plannedDockerCommand(operation+"-start"),
		plannedDockerCleanupCommand(operation+"-remove"),
	)
}

func plannedDockerCommand(operation string) policy.Command {
	return dockerCommand(governedDockerCommandPrefix + operation)
}

func plannedDockerCleanupCommand(operation string) policy.Command {
	return dockerCleanupCommand(governedDockerCommandPrefix + operation)
}

func MatchesPlannedCommand(expected, actual policy.Command) bool {
	if strings.HasPrefix(expected.Name, governedDockerCommandPrefix) {
		return matchesPlannedDockerCommand(expected, actual)
	}
	return matchesPlannedProducerCommand(expected, actual)
}

func matchesPlannedDockerCommand(expected, actual policy.Command) bool {
	if !samePlannedArtifactCommandBoundary(expected, actual) || !expectedDockerPlaceholder(expected) || !actualDockerCommand(actual) {
		return false
	}
	return sameStrings(expected.Environment, dockerClientEnvironment) && sameStrings(actual.Environment, dockerClientEnvironment) &&
		artifactSecurityResource(expected) && artifactSecurityResource(actual)
}

func expectedDockerPlaceholder(command policy.Command) bool {
	return len(command.Argv) == 1 && command.Argv[0] == "docker"
}

func actualDockerCommand(command policy.Command) bool {
	return len(command.Argv) > 1 && command.Argv[0] == "docker"
}

func artifactSecurityResource(command policy.Command) bool {
	return len(command.ExclusiveResources) == 1 && command.ExclusiveResources[0] == "artifact-security"
}

func matchesPlannedProducerCommand(expected, actual policy.Command) bool {
	return strings.HasPrefix(expected.Name, "artifact-security-producer-") && samePlannedArtifactCommandBoundary(expected, actual) &&
		sameStrings(expected.Argv, actual.Argv) && sameStrings(expected.ExclusiveResources, actual.ExclusiveResources) &&
		sameStrings(expected.Environment, actual.Environment) && len(expected.EnvironmentOverrides) == 1 && len(actual.EnvironmentOverrides) == 1 &&
		expected.EnvironmentOverrides[0] == "CODE_POLISHY_ARTIFACT_OUTPUT=${artifact-output}" &&
		strings.HasPrefix(actual.EnvironmentOverrides[0], "CODE_POLISHY_ARTIFACT_OUTPUT=") && strings.TrimPrefix(actual.EnvironmentOverrides[0], "CODE_POLISHY_ARTIFACT_OUTPUT=") != ""
}

func samePlannedArtifactCommandBoundary(expected, actual policy.Command) bool {
	return expected.Name == actual.Name && expected.Cwd == actual.Cwd && expected.TimeoutSeconds == actual.TimeoutSeconds && expected.SealedEnvironment == actual.SealedEnvironment
}

func IsCleanupCommand(command policy.Command) bool {
	return strings.HasPrefix(command.Name, governedDockerCommandPrefix) && strings.Contains(command.Name, "-remove")
}

func sameStrings(left, right []string) bool {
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

func scannerHasOpenVEX(repo repository.Repository) bool {
	locked, _, err := release.ReadLock(repo.Root)
	if err != nil || locked.Scanner == nil {
		return false
	}
	var manifest release.ScannerManifest
	if err := strictjson.Decode(locked.Scanner.Payload, &manifest); err != nil {
		return false
	}
	return openVEXHasStatements(manifest.OpenVEX)
}

func targetHasOpenVEX(repo repository.Repository, path string) bool {
	resolved, err := containedRepositoryPath(repo, path)
	if err != nil {
		return false
	}
	payload, err := readBoundedRegularFile(resolved, 64*1024)
	return err == nil && openVEXHasStatements(payload)
}

func openVEXHasStatements(payload []byte) bool {
	document, err := decodeOpenVEX(payload)
	return err == nil && len(document.Statements) > 0
}
