package model

import "testing"

func TestNewScenarioResult(t *testing.T) {
	result, err := NewScenarioResult(
		"duplicate",
		ScenarioPassed,
		10, 8, 7, 6, 1, 1, 2,
	)
	if err != nil {
		t.Fatal(err)
	}

	if result.PlannedAttempts() != 10 ||
		result.MaterializedAttempts() != 8 ||
		result.StartedAttempts() != 7 ||
		result.CompletedAttempts() != 6 ||
		result.InterruptedAttempts() != 1 ||
		result.SkippedAttempts() != 1 ||
		result.UnmaterializedAttempts() != 2 {
		t.Fatal("unexpected scenario counters")
	}
}

func TestNewScenarioResultRejectsInvalidInput(t *testing.T) {
	tests := []struct {
		name           string
		id             ScenarioID
		status         ScenarioStatus
		planned        uint64
		materialized   uint64
		started        uint64
		completed      uint64
		interrupted    uint64
		skipped        uint64
		unmaterialized uint64
	}{
		{
			name:   "empty ID",
			status: ScenarioPassed,
		},
		{
			name:   "invalid status",
			id:     "duplicate",
			status: "UNKNOWN",
		},
		{
			name:         "materialized exceeds planned",
			id:           "duplicate",
			status:       ScenarioPassed,
			planned:      1,
			materialized: 2,
		},
		{
			name:           "incorrect unmaterialized count",
			id:             "duplicate",
			status:         ScenarioPassed,
			planned:        3,
			materialized:   2,
			unmaterialized: 0,
		},
		{
			name:         "incorrect skipped count",
			id:           "duplicate",
			status:       ScenarioPassed,
			planned:      2,
			materialized: 2,
			started:      1,
			skipped:      0,
		},
		{
			name:         "incorrect interrupted count",
			id:           "duplicate",
			status:       ScenarioPassed,
			planned:      2,
			materialized: 2,
			started:      2,
			completed:    1,
			interrupted:  0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := NewScenarioResult(
				tt.id,
				tt.status,
				tt.planned,
				tt.materialized,
				tt.started,
				tt.completed,
				tt.interrupted,
				tt.skipped,
				tt.unmaterialized,
			)
			if err == nil {
				t.Fatal("expected constructor error")
			}
		})
	}
}

func TestNewExecutionResult(t *testing.T) {
	scenario, err := NewScenarioResult(
		"duplicate",
		ScenarioPassed,
		2, 2, 2, 2, 0, 0, 0,
	)
	if err != nil {
		t.Fatal(err)
	}

	input := []ScenarioResult{scenario}

	result, err := NewExecutionResult(
		"0123456789abcdef0123456789abcdef",
		ExperimentPass,
		input,
	)
	if err != nil {
		t.Fatal(err)
	}

	input[0] = ScenarioResult{}

	if len(result.ScenarioResults()) != 1 {
		t.Fatal("scenario results were not copied")
	}
	if result.ScenarioResults()[0].ScenarioID() != "duplicate" {
		t.Fatal("constructor retained caller-owned slice")
	}

	output := result.ScenarioResults()
	output[0] = ScenarioResult{}

	if result.ScenarioResults()[0].ScenarioID() != "duplicate" {
		t.Fatal("accessor exposed internal slice")
	}
}

func TestNewExecutionResultRejectsInvalidInput(t *testing.T) {
	tests := []struct {
		name      string
		runID     RunID
		status    ExperimentStatus
		scenarios []ScenarioResult
	}{
		{
			name:   "empty run ID",
			status: ExperimentPass,
		},
		{
			name:   "invalid status",
			runID:  "run-1",
			status: "UNKNOWN",
		},
		{
			name:   "duplicate scenario IDs",
			runID:  "run-1",
			status: ExperimentPass,
			scenarios: []ScenarioResult{
				{scenarioID: "duplicate", status: ScenarioPassed},
				{scenarioID: "duplicate", status: ScenarioPassed},
			},
		},
		{
			name:   "invalid scenario",
			runID:  "run-1",
			status: ExperimentPass,
			scenarios: []ScenarioResult{
				{scenarioID: "duplicate", status: "UNKNOWN"},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := NewExecutionResult(
				tt.runID,
				tt.status,
				tt.scenarios,
			)
			if err == nil {
				t.Fatal("expected constructor error")
			}
		})
	}
}
