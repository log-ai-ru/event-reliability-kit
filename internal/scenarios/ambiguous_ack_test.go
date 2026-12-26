package scenarios

import (
	"testing"

	"github.com/log-ai-ru/event-reliability-kit/internal/evidence"
	"github.com/log-ai-ru/event-reliability-kit/internal/model"
)

func newAmbiguousAckInput(t *testing.T, maxDeliveries uint64) ScenarioInput {
	t.Helper()

	payload, err := model.ParseJSONValue([]byte(`{"order":"synthetic-1"}`), 1024)
	if err != nil {
		t.Fatal(err)
	}

	event, err := model.NewLogicalEvent("event-1", 1, payload)
	if err != nil {
		t.Fatal(err)
	}

	parameters, err := model.ParseJSONValue([]byte(`{}`), 1024)
	if err != nil {
		t.Fatal(err)
	}

	constraints, err := evidence.NewScenarioConstraints(1_000_000, maxDeliveries)
	if err != nil {
		t.Fatal(err)
	}

	input, err := NewScenarioInput(
		"ambiguous-ack",
		[]model.LogicalEvent{event},
		[]model.TargetID{"target-1"},
		parameters,
		constraints,
	)
	if err != nil {
		t.Fatal(err)
	}

	return input
}

func TestAmbiguousAckPlannerCreatesTwoAttemptsForSameEvent(t *testing.T) {
	plan, err := (AmbiguousAckPlanner{}).BuildPlan(newAmbiguousAckInput(t, 2))
	if err != nil {
		t.Fatal(err)
	}

	evidencePlan := plan.EvidencePlan()
	events := evidencePlan.Events()
	steps := evidencePlan.Steps()

	if len(events) != 1 {
		t.Fatalf("expected one logical event, got %d", len(events))
	}

	if len(steps) != 2 {
		t.Fatalf("expected two delivery steps, got %d", len(steps))
	}

	for i, step := range steps {
		expected := uint64(i + 1)

		if step.EventID() != events[0].EventID() {
			t.Fatalf("step %d references a different logical event", expected)
		}

		if step.ScenarioStep() != expected || step.Order() != expected {
			t.Fatalf("step %d has unexpected identity or order", expected)
		}

		if step.TargetID() != "target-1" {
			t.Fatalf("step %d has unexpected target", expected)
		}
	}
}

func TestAmbiguousAckPlannerRejectsDeliveryLimitBelowTwo(t *testing.T) {
	if _, err := (AmbiguousAckPlanner{}).BuildPlan(newAmbiguousAckInput(t, 1)); err == nil {
		t.Fatal("expected delivery limit below two to be rejected")
	}
}

func TestAmbiguousAckPlannerRejectsWrongScenarioType(t *testing.T) {
	input := newAmbiguousAckInput(t, 2)

	wrongType, err := NewScenarioInput(
		"duplicate",
		input.Events(),
		input.TargetIDs(),
		input.EffectiveParameters(),
		input.Constraints(),
	)
	if err != nil {
		t.Fatal(err)
	}

	if _, err := (AmbiguousAckPlanner{}).BuildPlan(wrongType); err == nil {
		t.Fatal("expected wrong scenario type to be rejected")
	}
}
