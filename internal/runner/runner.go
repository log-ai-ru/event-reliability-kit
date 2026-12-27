package runner

import (
	"context"
	"errors"
	"time"

	"github.com/log-ai-ru/event-reliability-kit/internal/evaluator"
	"github.com/log-ai-ru/event-reliability-kit/internal/evidence"
	"github.com/log-ai-ru/event-reliability-kit/internal/model"
	"github.com/log-ai-ru/event-reliability-kit/internal/scenarios"
)

type ScenarioJob struct {
	ID      model.ScenarioID
	Input   scenarios.ScenarioInput
	Planner scenarios.ScenarioPlanner
}

type RunRequest struct {
	RunID         model.RunID
	SuiteID       model.SuiteID
	SuiteVersion  string
	SuiteDigest   string
	BinaryVersion string
	Seed          uint64

	EffectiveConfig evidence.EffectiveRunConfig

	Scenarios  []ScenarioJob
	TargetIDs  []model.TargetID
	Invariants []model.InvariantDefinition
}

type Runner struct {
	delivery  DeliveryPort
	oracle    ObservationPort
	evaluator InvariantEvaluator
	evidence  EvidenceCollector
}

func New(
	delivery DeliveryPort,
	oracle ObservationPort,
	evaluator InvariantEvaluator,
	collector EvidenceCollector,
) (*Runner, error) {
	if delivery == nil || oracle == nil || evaluator == nil || collector == nil {
		return nil, errors.New("all runner ports are required")
	}

	return &Runner{
		delivery:  delivery,
		oracle:    oracle,
		evaluator: evaluator,
		evidence:  collector,
	}, nil
}

func (r *Runner) Run(
	ctx context.Context,
	request RunRequest,
) (model.ExecutionResult, evidence.Snapshot, error) {
	if ctx == nil {
		return model.ExecutionResult{}, evidence.Snapshot{}, errors.New("context is required")
	}
	if request.RunID == "" || request.SuiteID == "" {
		return model.ExecutionResult{}, evidence.Snapshot{}, errors.New("run and suite IDs are required")
	}
	if len(request.Scenarios) == 0 {
		return model.ExecutionResult{}, evidence.Snapshot{}, errors.New("at least one scenario is required")
	}

	runOrigin := time.Now()
	plans := make([]scenarios.ScenarioPlan, len(request.Scenarios))
	seen := make(map[model.ScenarioID]struct{}, len(request.Scenarios))

	for i, job := range request.Scenarios {
		if job.ID == "" || job.Planner == nil {
			return model.ExecutionResult{}, evidence.Snapshot{}, errors.New("invalid scenario job")
		}
		if _, exists := seen[job.ID]; exists {
			return model.ExecutionResult{}, evidence.Snapshot{}, errors.New("duplicate scenario ID")
		}
		seen[job.ID] = struct{}{}

		plan, err := job.Planner.BuildPlan(job.Input)
		if err != nil {
			return model.ExecutionResult{}, evidence.Snapshot{}, err
		}
		plans[i] = plan
	}

	startedPayload, err := evidence.NewRunStartedPayload(
		request.SuiteID,
		request.SuiteVersion,
		request.SuiteDigest,
		request.BinaryVersion,
		request.Seed,
		request.EffectiveConfig,
	)
	if err != nil {
		return model.ExecutionResult{}, evidence.Snapshot{}, err
	}

	emptyContext, err := evidence.NewEnvelopeContext(nil, nil, nil, nil)
	if err != nil {
		return model.ExecutionResult{}, evidence.Snapshot{}, err
	}
	startCommand, err := evidence.NewAppendCommand(emptyContext, startedPayload)
	if err != nil {
		return model.ExecutionResult{}, evidence.Snapshot{}, err
	}
	if _, err := r.evidence.Append(startCommand); err != nil {
		return model.ExecutionResult{}, evidence.Snapshot{}, err
	}

	observations := evaluator.ObservationSet{
		Initial: make(map[model.TargetID]model.Observation),
		Final:   make(map[model.TargetID]model.Observation),
	}

	for _, targetID := range request.TargetIDs {
		observation, err := r.observeTarget(
			ctx, runOrigin, request.RunID, request.SuiteID,
			targetID, model.ObservationInitial, request.EffectiveConfig,
		)
		if err != nil {
			return model.ExecutionResult{}, evidence.Snapshot{}, err
		}
		observations.Initial[targetID] = observation
	}

	scenarioResults := make([]model.ScenarioResult, 0, len(request.Scenarios))

	for i, job := range request.Scenarios {
		scenarioID := job.ID
		eventContext, err := evidence.NewEnvelopeContext(
			&scenarioID, nil, nil, nil,
		)
		if err != nil {
			return model.ExecutionResult{}, evidence.Snapshot{}, err
		}

		plannedPayload, err := evidence.NewScenarioPlannedPayload(
			plans[i].EffectiveParameters(),
			plans[i].EvidencePlan(),
		)
		if err != nil {
			return model.ExecutionResult{}, evidence.Snapshot{}, err
		}
		plannedCommand, err := evidence.NewAppendCommand(eventContext, plannedPayload)
		if err != nil {
			return model.ExecutionResult{}, evidence.Snapshot{}, err
		}
		if _, err := r.evidence.Append(plannedCommand); err != nil {
			return model.ExecutionResult{}, evidence.Snapshot{}, err
		}

		startedScenarioPayload := evidence.NewScenarioStartedPayload()
		if err != nil {
			return model.ExecutionResult{}, evidence.Snapshot{}, err
		}
		startedScenarioCommand, err := evidence.NewAppendCommand(eventContext, startedScenarioPayload)
		if err != nil {
			return model.ExecutionResult{}, evidence.Snapshot{}, err
		}
		if _, err := r.evidence.Append(startedScenarioCommand); err != nil {
			return model.ExecutionResult{}, evidence.Snapshot{}, err
		}

		stats, err := r.executePlannedSteps(
			ctx,
			runOrigin,
			scenarioID,
			plans[i].EvidencePlan(),
			request.EffectiveConfig.Limits().MaxConcurrentRequests(),
		)
		if err != nil {
			return model.ExecutionResult{}, evidence.Snapshot{}, err
		}

		scenarioStatus := model.ScenarioPassed
		var scenarioError *model.ErrorCategory
		unmet := append([]string(nil), stats.unmet...)

		if stats.failed || stats.unmaterialized > 0 || stats.concurrencyFailed {
			scenarioStatus = model.ScenarioError

			category := model.ErrorTransport
			if stats.concurrencyFailed && !stats.failed && stats.unmaterialized == 0 {
				category = model.ErrorScenario
			}
			scenarioError = &category

			if stats.failed || stats.unmaterialized > 0 {
				unmet = append(unmet, "DELIVERY_EXECUTION_INCOMPLETE")
			}
		}
		completedPayload, err := evidence.NewScenarioCompletedPayload(
			scenarioStatus,
			stats.planned,
			stats.materialized,
			stats.started,
			stats.completed,
			stats.interrupted,
			stats.skipped,
			stats.unmaterialized,
			stats.overlaps,
			unmet,
			scenarioError,
		)
		if err != nil {
			return model.ExecutionResult{}, evidence.Snapshot{}, err
		}

		completedCommand, err := evidence.NewAppendCommand(eventContext, completedPayload)
		if err != nil {
			return model.ExecutionResult{}, evidence.Snapshot{}, err
		}
		if _, err := r.evidence.Append(completedCommand); err != nil {
			return model.ExecutionResult{}, evidence.Snapshot{}, err
		}

		scenarioResult, err := model.NewScenarioResult(
			scenarioID,
			scenarioStatus,
			stats.planned,
			stats.materialized,
			stats.started,
			stats.completed,
			stats.interrupted,
			stats.skipped,
			stats.unmaterialized,
		)
		if err != nil {
			return model.ExecutionResult{}, evidence.Snapshot{}, err
		}
		scenarioResults = append(scenarioResults, scenarioResult)
	}

	for _, targetID := range request.TargetIDs {
		observation, err := r.observeTarget(
			ctx, runOrigin, request.RunID, request.SuiteID,
			targetID, model.ObservationFinal, request.EffectiveConfig,
		)
		if err != nil {
			return model.ExecutionResult{}, evidence.Snapshot{}, err
		}
		observations.Final[targetID] = observation
	}

	invariantResults, err := r.evaluator.Evaluate(request.Invariants, observations)
	if err != nil {
		return model.ExecutionResult{}, evidence.Snapshot{}, err
	}

	definitions := make(map[model.InvariantID]model.InvariantDefinition, len(request.Invariants))
	for _, definition := range request.Invariants {
		definitions[definition.ID()] = definition
	}

	experimentStatus := model.ExperimentPass
	for _, scenarioResult := range scenarioResults {
		if scenarioResult.Status() == model.ScenarioError ||
			scenarioResult.Status() == model.ScenarioSkipped {
			experimentStatus = model.ExperimentError
		}
	}

	for _, result := range invariantResults {
		definition, exists := definitions[result.InvariantID()]
		if !exists {
			return model.ExecutionResult{}, evidence.Snapshot{}, errors.New("evaluator returned an unknown invariant")
		}

		_, hasActual := result.Actual()
		expected, hasExpected := definition.Expected()

		var actualPtr, expectedPtr *model.JSONValue
		if hasActual {
			marker, markerErr := newRedactionMarker()
			if markerErr != nil {
				return model.ExecutionResult{}, evidence.Snapshot{}, markerErr
			}
			actualPtr = &marker
		}
		if hasExpected {
			expectedPtr = &expected
		}

		var category *model.ErrorCategory
		if value, ok := result.ErrorCategory(); ok {
			category = &value
		}

		payload, err := evidence.NewInvariantEvaluatedPayload(
			result.InvariantID(), definition.Path(), definition.Operator(),
			result.Status(), actualPtr, expectedPtr, "", category,
		)
		if err != nil {
			return model.ExecutionResult{}, evidence.Snapshot{}, err
		}

		commandContext, err := evidence.NewEnvelopeContext(nil, nil, nil, nil)
		if err != nil {
			return model.ExecutionResult{}, evidence.Snapshot{}, err
		}
		command, err := evidence.NewAppendCommand(commandContext, payload)
		if err != nil {
			return model.ExecutionResult{}, evidence.Snapshot{}, err
		}
		if _, err := r.evidence.Append(command); err != nil {
			return model.ExecutionResult{}, evidence.Snapshot{}, err
		}

		switch result.Status() {
		case model.InvariantFailed:
			experimentStatus = model.ExperimentFail
		case model.InvariantError:
			if experimentStatus != model.ExperimentFail {
				experimentStatus = model.ExperimentError
			}
		}
	}

	if experimentStatus != model.ExperimentFail {
		for _, observation := range observations.Initial {
			if observation.Status() == model.ObservationFailed {
				experimentStatus = model.ExperimentError
			}
		}
		for _, observation := range observations.Final {
			if observation.Status() == model.ObservationFailed {
				experimentStatus = model.ExperimentError
			}
		}
	}

	finalization, err := evidence.NewFinalizationRequest(experimentStatus)
	if err != nil {
		return model.ExecutionResult{}, evidence.Snapshot{}, err
	}
	snapshot, err := r.evidence.Finalize(finalization)
	if err != nil {
		return model.ExecutionResult{}, evidence.Snapshot{}, err
	}

	execution, err := model.NewExecutionResult(
		request.RunID, experimentStatus, scenarioResults,
	)
	if err != nil {
		return model.ExecutionResult{}, evidence.Snapshot{}, err
	}

	return execution, snapshot, nil
}
