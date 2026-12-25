package scenarios

import (
	"testing"

	"github.com/log-ai-ru/event-reliability-kit/internal/evidence"
	"github.com/log-ai-ru/event-reliability-kit/internal/model"
)

func newOutOfOrderInput(t *testing.T, deliveryOrder string) ScenarioInput {
	t.Helper()

	events := make([]model.LogicalEvent, 0, 3)
	for i, id := range []string{"event-1", "event-2", "event-3"} {
		payload, err := model.ParseJSONValue([]byte(`{"id":"`+id+`"}`), 1024)
		if err != nil {
			t.Fatal(err)
		}

		event, err := model.NewLogicalEvent(model.EventID(id), uint64(i+1), payload)
		if err != nil {
			t.Fatal(err)
		}
		events = append(events, event)
	}

	parameters, err := model.ParseJSONValue(
		[]byte(`{"delivery_order":`+deliveryOrder+`}`),
		1024,
	)
	if err != nil {
		t.Fatal(err)
	}

	constraints, err := evidence.NewScenarioConstraints(1_000_000, 10)
	if err != nil {
		t.Fatal(err)
	}

	input, err := NewScenarioInput(
		"out-of-order",
		events,
		[]model.TargetID{"target-1"},
		parameters,
		constraints,
	)
	if err != nil {
		t.Fatal(err)
	}

	return input
}

func TestOutOfOrderPlannerCreatesExplicitDeliveryOrder(t *testing.T) {
	plan, err := (OutOfOrderPlanner{}).BuildPlan(
		newOutOfOrderInput(t, `["event-3","event-1","event-2"]`),
	)
	if err != nil {
		t.Fatal(err)
	}

	evidencePlan := plan.EvidencePlan()
	events := evidencePlan.Events()
	steps := evidencePlan.Steps()

	if len(events) != 3 || len(steps) != 3 {
		t.Fatalf("unexpected plan sizes: events=%d steps=%d", len(events), len(steps))
	}

	for i, event := range events {
		if event.EventID() != model.EventID("event-"+string(rune('1'+i))) {
			t.Fatalf("unexpected logical event at position %d: %s", i, event.EventID())
		}
		if event.LogicalOrder() != uint64(i+1) {
			t.Fatalf("unexpected logical order at position %d", i)
		}
	}

	expected := []model.EventID{"event-3", "event-1", "event-2"}
	for i, step := range steps {
		if step.EventID() != expected[i] {
			t.Fatalf("step %d: expected %s, got %s", i, expected[i], step.EventID())
		}
		if step.Order() != uint64(i+1) || step.ScenarioStep() != uint64(i+1) {
			t.Fatalf("step %d has unexpected order or identity", i)
		}
	}
}

func TestOutOfOrderPlannerRejectsInvalidDeliveryOrder(t *testing.T) {
	tests := []struct {
		name  string
		order string
	}{
		{"logical order", `["event-1","event-2","event-3"]`},
		{"duplicate", `["event-1","event-1","event-3"]`},
		{"unknown event", `["event-1","event-2","unknown"]`},
		{"missing event", `["event-1","event-2"]`},
		{"non-string item", `["event-1",2,"event-3"]`},
		{"not an array", `"event-3"`},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			_, err := (OutOfOrderPlanner{}).BuildPlan(
				newOutOfOrderInput(t, test.order),
			)
			if err == nil {
				t.Fatal("expected invalid delivery order to be rejected")
			}
		})
	}
}

func TestOutOfOrderPlannerRejectsWrongScenarioType(t *testing.T) {
	input := newOutOfOrderInput(t, `["event-3","event-1","event-2"]`)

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

	if _, err := (OutOfOrderPlanner{}).BuildPlan(wrongType); err == nil {
		t.Fatal("expected wrong scenario type to be rejected")
	}
}
