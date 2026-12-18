package policy

import (
	"errors"
	"fmt"
	"strings"
)

func validateVerification(config *Config) error {
	if err := validateTrustedMergeTarget(config.Verification.TrustedMergeTarget); err != nil {
		return err
	}
	return validateMergeGate(config)
}

func validateTrustedMergeTarget(target string) error {
	if target == "" {
		return nil
	}
	if strings.TrimSpace(target) != target || strings.HasPrefix(target, "-") || strings.ContainsAny(target, " \t\r\n\x00") {
		return errors.New("verification.trustedMergeTarget must be a non-option Git reference without whitespace")
	}
	return nil
}

func validateMergeGate(config *Config) error {
	mergeGate := config.Verification.MergeGate
	if mergeGate == nil {
		return nil
	}
	for _, module := range mergeGate.RecommendedModules {
		if _, exists := config.ModuleByName[module]; !exists {
			return fmt.Errorf("verification.mergeGate.recommendedModules references unknown module %q", module)
		}
	}
	return nil
}
