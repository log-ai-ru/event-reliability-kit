package model

import "errors"

type ScenarioID string

type ScenarioStatus string

const (
	ScenarioPassed  ScenarioStatus = "PASSED"
	ScenarioFailed  ScenarioStatus = "FAILED"
	ScenarioError   ScenarioStatus = "ERROR"
	ScenarioSkipped ScenarioStatus = "SKIPPED"
)

func (s ScenarioStatus) IsValid() bool {
	switch s {
	case ScenarioPassed, ScenarioFailed, ScenarioError, ScenarioSkipped:
		return true
	default:
		return false
	}
}

type ScenarioResult struct {
	scenarioID ScenarioID
	status     ScenarioStatus

	plannedAttempts        uint64
	materializedAttempts   uint64
	startedAttempts        uint64
	completedAttempts      uint64
	interruptedAttempts    uint64
	skippedAttempts        uint64
	unmaterializedAttempts uint64
}

func NewScenarioResult(
	scenarioID ScenarioID,
	status ScenarioStatus,
	planned uint64,
	materialized uint64,
	started uint64,
	completed uint64,
	interrupted uint64,
	skipped uint64,
	unmaterialized uint64,
) (ScenarioResult, error) {
	if scenarioID == "" {
		return ScenarioResult{}, errors.New("scenario ID is required")
	}
	if !status.IsValid() {
		return ScenarioResult{}, errors.New("invalid scenario status")
	}

	if materialized > planned ||
		unmaterialized != planned-materialized {
		return ScenarioResult{}, errors.New("planned attempt counters are inconsistent")
	}

	if started > materialized ||
		skipped != materialized-started {
		return ScenarioResult{}, errors.New("materialized attempt counters are inconsistent")
	}

	if completed > started ||
		interrupted != started-completed {
		return ScenarioResult{}, errors.New("started attempt counters are inconsistent")
	}

	return ScenarioResult{
		scenarioID:             scenarioID,
		status:                 status,
		plannedAttempts:        planned,
		materializedAttempts:   materialized,
		startedAttempts:        started,
		completedAttempts:      completed,
		interruptedAttempts:    interrupted,
		skippedAttempts:        skipped,
		unmaterializedAttempts: unmaterialized,
	}, nil
}

func (r ScenarioResult) ScenarioID() ScenarioID {
	return r.scenarioID
}

func (r ScenarioResult) Status() ScenarioStatus {
	return r.status
}

func (r ScenarioResult) PlannedAttempts() uint64 {
	return r.plannedAttempts
}

func (r ScenarioResult) MaterializedAttempts() uint64 {
	return r.materializedAttempts
}

func (r ScenarioResult) StartedAttempts() uint64 {
	return r.startedAttempts
}

func (r ScenarioResult) CompletedAttempts() uint64 {
	return r.completedAttempts
}

func (r ScenarioResult) InterruptedAttempts() uint64 {
	return r.interruptedAttempts
}

func (r ScenarioResult) SkippedAttempts() uint64 {
	return r.skippedAttempts
}

func (r ScenarioResult) UnmaterializedAttempts() uint64 {
	return r.unmaterializedAttempts
}

type ExperimentStatus string

const (
	ExperimentPass  ExperimentStatus = "PASS"
	ExperimentFail  ExperimentStatus = "FAIL"
	ExperimentError ExperimentStatus = "ERROR"
)

func (s ExperimentStatus) IsValid() bool {
	switch s {
	case ExperimentPass, ExperimentFail, ExperimentError:
		return true
	default:
		return false
	}
}

type ExecutionResult struct {
	runID           RunID
	status          ExperimentStatus
	scenarioResults []ScenarioResult
}

func NewExecutionResult(
	runID RunID,
	status ExperimentStatus,
	scenarios []ScenarioResult,
) (ExecutionResult, error) {
	if runID == "" {
		return ExecutionResult{}, errors.New("run ID is required")
	}
	if !status.IsValid() {
		return ExecutionResult{}, errors.New("invalid experiment status")
	}

	copied := make([]ScenarioResult, len(scenarios))
	copy(copied, scenarios)

	seen := make(map[ScenarioID]struct{}, len(copied))
	for _, scenario := range copied {
		if scenario.scenarioID == "" || !scenario.status.IsValid() {
			return ExecutionResult{}, errors.New("invalid scenario result")
		}
		if _, exists := seen[scenario.scenarioID]; exists {
			return ExecutionResult{}, errors.New("duplicate scenario ID")
		}
		seen[scenario.scenarioID] = struct{}{}
	}

	return ExecutionResult{
		runID:           runID,
		status:          status,
		scenarioResults: copied,
	}, nil
}

func (r ExecutionResult) RunID() RunID {
	return r.runID
}

func (r ExecutionResult) Status() ExperimentStatus {
	return r.status
}

func (r ExecutionResult) ScenarioResults() []ScenarioResult {
	result := make([]ScenarioResult, len(r.scenarioResults))
	copy(result, r.scenarioResults)
	return result
}
