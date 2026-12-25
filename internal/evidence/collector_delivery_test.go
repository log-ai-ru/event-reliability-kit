package evidence

import (
	"testing"
	"time"

	"github.com/log-ai-ru/event-reliability-kit/internal/model"
)

func newDeliveryTestCollector(t *testing.T) (*Collector, EnvelopeContext, model.EventID, model.DeliveryID) {
	return newDeliveryTestCollectorForScenario(t, "duplicate")
}

func newDeliveryTestCollectorForScenario(t *testing.T, scenarioType string) (*Collector, EnvelopeContext, model.EventID, model.DeliveryID) {
	t.Helper()

	origin := time.Now()
	collector, err := NewCollector(origin, func() time.Time {
		return origin.Add(time.Millisecond)
	})
	if err != nil {
		t.Fatal(err)
	}

	limits, err := NewEffectiveLimits(1, 1, 1, 1, 1, 1, 1, 100, 1, 1, 1, 1)
	if err != nil {
		t.Fatal(err)
	}
	policy, err := NewEffectiveNetworkPolicy(NetworkModeLocalOnly, false, false)
	if err != nil {
		t.Fatal(err)
	}
	execution, err := NewEffectiveExecutionConfig(1, 1)
	if err != nil {
		t.Fatal(err)
	}
	config, err := NewEffectiveRunConfig(limits, policy, execution)
	if err != nil {
		t.Fatal(err)
	}
	runPayload, err := NewRunStartedPayload("suite", "1.0.0", "digest", "binary", 1, config)
	if err != nil {
		t.Fatal(err)
	}
	runCommand, err := NewAppendCommand(EnvelopeContext{}, runPayload)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := collector.Append(runCommand); err != nil {
		t.Fatal(err)
	}

	scenarioID := model.ScenarioID("scenario-1")
	eventID := model.EventID("event-1")
	targetID := model.TargetID("target-1")
	deliveryID := model.DeliveryID("delivery-1")

	logicalEvent, err := NewPlannedLogicalEvent(eventID, 1, 1, model.NewJSONNull())
	if err != nil {
		t.Fatal(err)
	}
	step, err := NewPlannedStep(1, eventID, targetID, 1)
	if err != nil {
		t.Fatal(err)
	}
	constraints, err := NewScenarioConstraints(100, 1)
	if err != nil {
		t.Fatal(err)
	}
	plan, err := NewScenarioPlanEvidence(scenarioType, []PlannedLogicalEvent{logicalEvent}, []PlannedStep{step}, nil, constraints)
	if err != nil {
		t.Fatal(err)
	}
	planned, err := NewScenarioPlannedPayload(model.NewJSONNull(), plan)
	if err != nil {
		t.Fatal(err)
	}

	scenarioContext, err := NewEnvelopeContext(&scenarioID, nil, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	appendScenario := func(payload EventPayload) {
		t.Helper()
		command, err := NewAppendCommand(scenarioContext, payload)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := collector.Append(command); err != nil {
			t.Fatal(err)
		}
	}
	appendScenario(planned)
	appendScenario(NewScenarioStartedPayload())

	return collector, scenarioContext, eventID, deliveryID
}

func appendDeliveryTestEvent(t *testing.T, collector *Collector, scenarioContext EnvelopeContext, eventID model.EventID, deliveryID model.DeliveryID, payload EventPayload) error {
	t.Helper()
	scenarioID, _ := scenarioContext.ScenarioID()
	context, err := NewEnvelopeContext(&scenarioID, nil, &eventID, &deliveryID)
	if err != nil {
		t.Fatal(err)
	}
	command, err := NewAppendCommand(context, payload)
	if err != nil {
		t.Fatal(err)
	}
	_, err = collector.Append(command)
	return err
}

func TestCollectorRejectsDuplicateScenarioStep(t *testing.T) {
	collector, context, eventID, deliveryID := newDeliveryTestCollector(t)

	firstPayload, err := NewDeliveryStartedPayload(1, 1, 0)
	if err != nil {
		t.Fatal(err)
	}
	if err := appendDeliveryTestEvent(t, collector, context, eventID, deliveryID, firstPayload); err != nil {
		t.Fatal(err)
	}

	secondID := model.DeliveryID("delivery-2")
	secondPayload, err := NewDeliveryStartedPayload(2, 1, 0)
	if err != nil {
		t.Fatal(err)
	}
	if err := appendDeliveryTestEvent(t, collector, context, eventID, secondID, secondPayload); err == nil {
		t.Fatal("expected duplicate scenario step rejection")
	}
	if got := len(collector.Events()); got != 4 {
		t.Fatalf("rejected append changed evidence: got %d events, want 4", got)
	}
}

func TestCollectorRejectsScenarioCompletionWithUnfinishedDelivery(t *testing.T) {
	collector, context, eventID, deliveryID := newDeliveryTestCollector(t)

	startedPayload, err := NewDeliveryStartedPayload(1, 1, 0)
	if err != nil {
		t.Fatal(err)
	}
	if err := appendDeliveryTestEvent(t, collector, context, eventID, deliveryID, startedPayload); err != nil {
		t.Fatal(err)
	}

	scenarioID, _ := context.ScenarioID()
	completed, err := NewScenarioCompletedPayload(
		model.ScenarioError, 1, 1, 1, 1, 0, 0, 0,
		nil, []string{"DELIVERY_UNFINISHED"}, nil,
	)
	if err != nil {
		t.Fatal(err)
	}
	scenarioContext, err := NewEnvelopeContext(&scenarioID, nil, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	command, err := NewAppendCommand(scenarioContext, completed)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := collector.Append(command); err == nil {
		t.Fatal("expected unfinished delivery rejection")
	}
	if got := len(collector.Events()); got != 4 {
		t.Fatalf("rejected append changed evidence: got %d events, want 4", got)
	}
}

func TestCollectorRejectsMismatchedScenarioCounters(t *testing.T) {
	collector, context, _, _ := newDeliveryTestCollector(t)

	scenarioID, _ := context.ScenarioID()
	completed, err := NewScenarioCompletedPayload(
		model.ScenarioPassed, 2, 0, 0, 0, 0, 0, 2,
		nil, nil, nil,
	)
	if err != nil {
		t.Fatal(err)
	}
	scenarioContext, err := NewEnvelopeContext(&scenarioID, nil, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	command, err := NewAppendCommand(scenarioContext, completed)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := collector.Append(command); err == nil {
		t.Fatal("expected planned counter mismatch rejection")
	}
	if got := len(collector.Events()); got != 3 {
		t.Fatalf("rejected append changed evidence: got %d events, want 3", got)
	}
}
