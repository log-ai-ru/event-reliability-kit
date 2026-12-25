package scenarios

import (
	"testing"

	"github.com/log-ai-ru/event-reliability-kit/internal/evidence"
	"github.com/log-ai-ru/event-reliability-kit/internal/model"
)

func newDuplicateInput(t *testing.T, repetitions string, maxDeliveries uint64) ScenarioInput {
	t.Helper()

	payload, err := model.ParseJSONValue([]byte(`{"order":"synthetic-1"}`), 1024)
	if err != nil {
		t.Fatal(err)
	}

	event, err := model.NewLogicalEvent("event-1", 1, payload)
	if err != nil {
		t.Fatal(err)
	}

	parameters, err := model.ParseJSONValue(
		[]byte(`{"repetitions":`+repetitions+`}`),
		1024,
	)
	if err != nil {
		t.Fatal(err)
	}

	constraints, err := evidence.NewScenarioConstraints(1_000_000, maxDeliveries)
	if err != nil {
		t.Fatal(err)
	}

	input, err := NewScenarioInput(
		"duplicate",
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

func TestDuplicatePlannerCreatesRepeatedDeliverySteps(t *testing.T) {
	plan, err := (DuplicatePlanner{}).BuildPlan(newDuplicateInput(t, "3", 5))
	if err != nil {
		t.Fatal(err)
	}

	evidencePlan := plan.EvidencePlan()
	events := evidencePlan.Events()
	steps := evidencePlan.Steps()

	if len(events) != 1 {
		t.Fatalf("expected one logical event, got %d", len(events))
	}
	if len(steps) != 3 {
		t.Fatalf("expected three delivery steps, got %d", len(steps))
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

func TestDuplicatePlannerRejectsInvalidRepetitions(t *testing.T) {
	for _, value := range []string{"0", "-1", "1.5", `"3"`, "18446744073709551616"} {
		t.Run(value, func(t *testing.T) {
			if _, err := (DuplicatePlanner{}).BuildPlan(newDuplicateInput(t, value, 10)); err == nil {
				t.Fatal("expected invalid repetitions to be rejected")
			}
		})
	}
}

func TestDuplicatePlannerRejectsDeliveryLimitExceeded(t *testing.T) {
	_, err := (DuplicatePlanner{}).BuildPlan(newDuplicateInput(t, "3", 2))
	if err == nil {
		t.Fatal("expected delivery limit to be enforced")
	}
}

func TestDuplicatePlannerRejectsWrongScenarioType(t *testing.T) {
	input := newDuplicateInput(t, "2", 5)

	parameters := input.EffectiveParameters()
	constraints := input.Constraints()
	events := input.Events()
	targets := input.TargetIDs()

	wrongType, err := NewScenarioInput(
		"concurrent",
		events,
		targets,
		parameters,
		constraints,
	)
	if err != nil {
		t.Fatal(err)
	}

	if _, err := (DuplicatePlanner{}).BuildPlan(wrongType); err == nil {
		t.Fatal("expected wrong scenario type to be rejected")
	}
}
