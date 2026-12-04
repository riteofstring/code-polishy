package engine

import (
	"context"

	"github.com/riteofstring/code-polishy/internal/artifactsecurity"
	"github.com/riteofstring/code-polishy/internal/policy"
	"github.com/riteofstring/code-polishy/internal/quality"
	"github.com/riteofstring/code-polishy/internal/repository"
	testpolicy "github.com/riteofstring/code-polishy/internal/testing"
)

func (engine *Engine) mergeGateAfterChecks(ctx context.Context, selection repository.Selection, tests testpolicy.Plan, checked Report, buildNote string) (report Report, err error) {
	prepared, preparation := artifactsecurity.Prepare(ctx, engine.Repository, engine.Runner)
	defaultFindingPhase(preparation.Findings, policy.VerificationSecurity)
	report = engine.combine(checked, Report{Findings: preparation.Findings, Notes: preparation.Notes})
	if HasFindings(report) {
		report.Security = &policy.SecurityVerification{Status: "unavailable", CheckedAt: engine.securityNow()}
		return report, nil
	}
	if prepared != nil {
		defer func() {
			findings := prepared.Close()
			if len(findings) > 0 {
				defaultFindingPhase(findings, policy.VerificationSecurity)
				report.Findings = append(report.Findings, findings...)
				if report.Security != nil {
					report.Security.Status = "failed"
				}
				report = engine.normalizeReport(report)
			}
		}()
	}
	scoped := *engine
	scoped.preparedArtifactScan = prepared
	verified, err := scoped.testExactPlan(ctx, tests, selection, true)
	report = engine.combine(report, verified)
	if err != nil || HasFindings(verified) {
		return report, err
	}
	buildFindings := quality.RunCommands(ctx, scoped.Repository, selection, scoped.Runner, "build")
	built := engine.finish(buildFindings, []string{buildNote})
	report = engine.combine(report, built)
	if HasFindings(built) {
		return report, nil
	}
	supply, err := scoped.SupplyChain(ctx, false)
	return engine.combine(report, supply), err
}
