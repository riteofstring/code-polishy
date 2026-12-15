package engine

import (
	"context"
	"errors"
	"fmt"

	"github.com/riteofstring/code-polishy/internal/architecturereview"
	"github.com/riteofstring/code-polishy/internal/gaterun"
	"github.com/riteofstring/code-polishy/internal/policy"
	"github.com/riteofstring/code-polishy/internal/repository"
	testpolicy "github.com/riteofstring/code-polishy/internal/testing"
)

type checkpointGateState struct {
	Base                string
	Candidate           string
	Scope               string
	ExactBase           string
	ReliabilityReminder *ReliabilityReminder
}

type checkpointGatePreparation struct {
	state                checkpointGateState
	plan                 MergeGateExecutionPlan
	workingTreeCandidate bool
	documentation        bool
}

type checkpointGateExecution struct {
	controller    *gateRunController
	state         checkpointGateState
	plan          MergeGateExecutionPlan
	selection     repository.Selection
	commands      []MergeGateExecutionCommand
	documentation bool
}

func (engine *Engine) CheckpointGate(ctx context.Context, base string) (Report, error) {
	preparation, err := engine.prepareCheckpointGate(base)
	if err != nil {
		return Report{}, err
	}
	controller, err := newGateRunController(
		engine, gaterun.CheckpointGate, base, preparation.plan.Selection.Base,
		preparation.state.Candidate, preparation.plan.Level, preparation.plan.Commands, false,
	)
	if err != nil {
		return Report{}, err
	}
	controller.workingTreeCandidate = preparation.workingTreeCandidate
	return engine.executeCheckpointGate(ctx, checkpointGateExecution{
		controller: controller, state: preparation.state, plan: preparation.plan,
		selection: preparation.plan.Selection, commands: preparation.plan.Commands, documentation: preparation.documentation,
	})
}

func (engine *Engine) prepareCheckpointGate(base string) (checkpointGatePreparation, error) {
	selection, err := engine.Repository.SelectBase(base)
	if err != nil {
		return checkpointGatePreparation{}, err
	}
	documentation := engine.Repository.ClassifyDocumentationCandidate(selection).Ordinary
	candidate, workingTreeCandidate, err := gateCandidateIdentity(engine.Repository, selection, documentation)
	if err != nil {
		return checkpointGatePreparation{}, err
	}
	commands, tests, err := engine.checkpointGateCommands(selection, documentation)
	if err != nil {
		return checkpointGatePreparation{}, err
	}
	commands = append(commands, mergeGateSuiteCommands(engine.Repository, tests.Suites)...)
	state, plan := checkpointGateStateAndPlan(base, candidate, selection, documentation, tests, commands)
	state.ReliabilityReminder = engine.reliabilityReminder(selection.Candidate)
	return checkpointGatePreparation{
		state: state, plan: plan, workingTreeCandidate: workingTreeCandidate, documentation: documentation,
	}, nil
}

func checkpointGateStateAndPlan(base, candidate string, selection repository.Selection, documentation bool, tests testpolicy.Plan, commands []MergeGateExecutionCommand) (checkpointGateState, MergeGateExecutionPlan) {
	scope := architecturereview.CheckpointScopeChanged
	level := testpolicy.MergeLevelRecommended
	if documentation {
		scope = architecturereview.CheckpointScopeDocumentation
		level = testpolicy.MergeLevelDocumentation
	}
	state := checkpointGateState{Base: base, Candidate: candidate, Scope: scope, ExactBase: selection.Base}
	return state, MergeGateExecutionPlan{Level: level, Selection: selection, Tests: tests, Commands: commands}
}

func (engine *Engine) executeCheckpointGate(ctx context.Context, execution checkpointGateExecution) (Report, error) {
	if execution.documentation {
		return engine.executeDocumentationCheckpointGate(ctx, execution)
	}
	return engine.executeChangedCheckpointGate(ctx, execution)
}

func (engine *Engine) executeDocumentationCheckpointGate(ctx context.Context, execution checkpointGateExecution) (Report, error) {
	report, gateErr := engine.documentationMergeGate(ctx, execution.selection)
	return engine.finalizeAcceptedCheckpointGate(ctx, execution.controller, report, gateErr, execution.state)
}

func (engine *Engine) executeChangedCheckpointGate(ctx context.Context, execution checkpointGateExecution) (Report, error) {
	plannedRunner := &mergeGatePlannedRunner{repo: engine.Repository, root: engine.Repository.Root, delegate: execution.controller.runner, expected: execution.commands}
	plannedEngine := *engine
	plannedEngine.Runner = plannedRunner
	report, testErr := engine.checkpointChecksAndTests(ctx, plannedEngine, execution.selection, execution.plan.Tests)
	if testErr != nil {
		return execution.controller.finalize(engine, checkpointGateReport(report, execution.state), testErr)
	}
	gateErr := checkpointPlannedRunnerError(plannedRunner, report, execution.commands)
	return engine.finalizeAcceptedCheckpointGate(ctx, execution.controller, report, gateErr, execution.state)
}

func (engine *Engine) checkpointChecksAndTests(ctx context.Context, plannedEngine Engine, selection repository.Selection, tests testpolicy.Plan) (Report, error) {
	report := plannedEngine.Check(ctx, selection, "check")
	if HasFindings(report) {
		return report, nil
	}
	tested, err := plannedEngine.testExactPlan(ctx, tests, selection, true)
	return engine.combine(report, tested), err
}

func checkpointPlannedRunnerError(commandRunner *mergeGatePlannedRunner, report Report, commands []MergeGateExecutionCommand) error {
	if commandRunner.err != nil || HasFindings(report) || commandRunner.next == len(commands) {
		return commandRunner.err
	}
	return fmt.Errorf("checkpoint gate completed before planned command %d of %d", commandRunner.next+1, len(commands))
}

func checkpointGateReport(report Report, state checkpointGateState) Report {
	report.ReliabilityReminder = state.ReliabilityReminder
	return withCheckpointPolicy(report, state.Scope, state.Base, state.Candidate, "")
}

func (engine *Engine) checkpointGateCommands(selection repository.Selection, documentation bool) ([]MergeGateExecutionCommand, testpolicy.Plan, error) {
	if documentation {
		return []MergeGateExecutionCommand{}, testpolicy.Plan{Suites: []policy.TestSuite{}}, nil
	}
	tests, err := testpolicy.BuildPlan(engine.Repository, testpolicy.Request{Changed: selection})
	if err != nil {
		return nil, testpolicy.Plan{}, err
	}
	return mergeGateCheckCommands(gaterun.Check, plannedPolicyCheckCommands(engine.Repository, selection, "check")), tests, nil
}

func (engine *Engine) finalizeAcceptedCheckpointGate(ctx context.Context, controller *gateRunController, report Report, gateErr error, state checkpointGateState) (Report, error) {
	report = checkpointGateReport(report, state)
	if gateErr != nil || HasFindings(report) {
		return controller.finalize(engine, report, gateErr)
	}
	prepared, err := controller.preparePassed(engine, &report)
	if err != nil {
		return controller.finalizeOperational(report, err)
	}
	recorded, err := architecturereview.RecordCheckpoint(ctx, engine.Repository, architecturereview.RecordCheckpointOptions{
		Base: state.ExactBase, Candidate: state.Candidate, Scope: state.Scope, GateRun: prepared.Evidence(),
	})
	if err != nil {
		return controller.finalizeOperational(report, errors.Join(err, prepared.Abort()))
	}
	final, err := prepared.Commit()
	if err != nil {
		return controller.finalizeOperational(report, errors.Join(err, prepared.Discard()))
	}
	report.GateRunPolicy = controller.gateRunPolicy(gaterun.RunPassed, final)
	report.Notes = append(report.Notes, "recorded accepted checkpoint "+state.Candidate)
	return withCheckpointPolicy(report, state.Scope, state.Base, state.Candidate, recorded.ReceiptPath), nil
}
