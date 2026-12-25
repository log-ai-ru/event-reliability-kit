package scenarios

import (
	"testing"

	"github.com/log-ai-ru/event-reliability-kit/internal/evidence"
	"github.com/log-ai-ru/event-reliability-kit/internal/model"
)

func testScenarioInput(t *testing.T) ScenarioInput {
	t.Helper()

	payload, err := model.ParseJSONValue([]byte(`{"id":"event-1"}`), 1024)
	if err != nil {
		t.Fatal(err)
	}

	event, err := model.NewLogicalEvent("event-1", 1, payload)
	if err != nil {
		t.Fatal(err)
	}

	constraints, err := evidence.NewScenarioConstraints(1_000_000, 10)
	if err != nil {
		t.Fatal(err)
	}

	parameters, err := model.ParseJSONValue([]byte(`{"repetitions":2}`), 1024)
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

func TestNewScenarioInputRejectsUnsupportedType(t *testing.T) {
	input := testScenarioInput(t)

	_, err := NewScenarioInput(
		"unknown",
		input.Events(),
		input.TargetIDs(),
		input.EffectiveParameters(),
		input.Constraints(),
	)
	if err == nil {
		t.Fatal("expected unsupported scenario type to be rejected")
	}
}

func TestScenarioInputDefensiveSlices(t *testing.T) {
	input := testScenarioInput(t)

	events := input.Events()
	targets := input.TargetIDs()

	events[0] = model.LogicalEvent{}
	targets[0] = ""

	if input.Events()[0].ID() != "event-1" {
		t.Fatal("events accessor exposed internal slice")
	}
	if input.TargetIDs()[0] != "target-1" {
		t.Fatal("target IDs accessor exposed internal slice")
	}
}

func TestScenarioPlanRejectsInvalidParameters(t *testing.T) {
	_, err := NewScenarioPlan(model.JSONValue{}, evidence.ScenarioPlanEvidence{})
	if err == nil {
		t.Fatal("expected invalid parameters to be rejected")
	}
}

func TestValidScenarioType(t *testing.T) {
	for _, scenarioType := range []string{
		"duplicate",
		"out-of-order",
		"ambiguous-ack",
		"concurrent",
	} {
		if !validScenarioType(scenarioType) {
			t.Errorf("scenario type %q was rejected", scenarioType)
		}
	}
}
