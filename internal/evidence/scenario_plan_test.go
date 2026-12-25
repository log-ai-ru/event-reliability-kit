package evidence

import (
	"testing"

	"github.com/log-ai-ru/event-reliability-kit/internal/model"
)

func validTestPlan(t *testing.T) ScenarioPlanEvidence {
	t.Helper()

	payload := model.NewJSONString("synthetic")
	event, err := NewPlannedLogicalEvent("event-1", 1, 1, payload)
	if err != nil {
		t.Fatal(err)
	}
	step, err := NewPlannedStep(1, "event-1", "target-1", 1)
	if err != nil {
		t.Fatal(err)
	}
	constraints, err := NewScenarioConstraints(1_000_000, 10)
	if err != nil {
		t.Fatal(err)
	}

	plan, err := NewScenarioPlanEvidence(
		"duplicate",
		[]PlannedLogicalEvent{event},
		[]PlannedStep{step},
		nil,
		constraints,
	)
	if err != nil {
		t.Fatal(err)
	}
	return plan
}

func TestScenarioPlanEvidenceDefensiveCopies(t *testing.T) {
	plan := validTestPlan(t)

	events := plan.Events()
	events[0] = PlannedLogicalEvent{}

	steps := plan.Steps()
	steps[0] = PlannedStep{}

	if plan.Events()[0].EventID() != "event-1" {
		t.Fatal("event catalogue changed through accessor")
	}
	if plan.Steps()[0].ScenarioStep() != 1 {
		t.Fatal("plan steps changed through accessor")
	}
}

func TestScenarioPlanEvidenceRejectsInvalidReferences(t *testing.T) {
	payload := model.NewJSONString("synthetic")
	event, err := NewPlannedLogicalEvent("event-1", 1, 1, payload)
	if err != nil {
		t.Fatal(err)
	}
	constraints, err := NewScenarioConstraints(100, 10)
	if err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		name  string
		steps []PlannedStep
	}{
		{
			name: "unknown event",
			steps: []PlannedStep{
				mustPlannedStep(t, 1, "missing-event", "target-1", 1),
			},
		},
		{
			name: "duplicate scenario step",
			steps: []PlannedStep{
				mustPlannedStep(t, 1, "event-1", "target-1", 1),
				mustPlannedStep(t, 1, "event-1", "target-1", 2),
			},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			_, err := NewScenarioPlanEvidence(
				"duplicate",
				[]PlannedLogicalEvent{event},
				test.steps,
				nil,
				constraints,
			)
			if err == nil {
				t.Fatal("expected invalid plan rejection")
			}
		})
	}
}

func TestConcurrencyGroupValidation(t *testing.T) {
	barrier, err := NewBarrierPlan(2, true)
	if err != nil {
		t.Fatal(err)
	}

	_, err = NewConcurrencyGroup(
		"group-1",
		[]uint64{1, 2},
		2,
		barrier,
		2,
		100,
	)
	if err != nil {
		t.Fatalf("valid concurrency group rejected: %v", err)
	}

	_, err = NewConcurrencyGroup(
		"group-2",
		[]uint64{1, 2},
		2,
		barrier,
		3,
		100,
	)
	if err == nil {
		t.Fatal("expected rejection when overlap threshold exceeds worker count")
	}
}

func mustPlannedStep(
	t *testing.T,
	scenarioStep uint64,
	eventID model.EventID,
	targetID model.TargetID,
	order uint64,
) PlannedStep {
	t.Helper()
	step, err := NewPlannedStep(scenarioStep, eventID, targetID, order)
	if err != nil {
		t.Fatal(err)
	}
	return step
}
