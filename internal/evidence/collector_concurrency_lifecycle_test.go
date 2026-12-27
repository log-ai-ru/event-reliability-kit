package evidence

import (
	"testing"

	"github.com/log-ai-ru/event-reliability-kit/internal/model"
)

func newConcurrencyLifecycleFixture(t *testing.T) (*collectorState, *scenarioLifecycle) {
	t.Helper()

	event, err := NewPlannedLogicalEvent("event-1", 1, 1, model.NewJSONNull())
	if err != nil {
		t.Fatal(err)
	}

	step1, err := NewPlannedStep(1, "event-1", "target-1", 1)
	if err != nil {
		t.Fatal(err)
	}
	step2, err := NewPlannedStep(2, "event-1", "target-2", 2)
	if err != nil {
		t.Fatal(err)
	}

	barrier, err := NewBarrierPlan(2, true)
	if err != nil {
		t.Fatal(err)
	}

	group, err := NewConcurrencyGroup(
		"group-1",
		[]uint64{1, 2},
		2,
		barrier,
		2,
		100,
	)
	if err != nil {
		t.Fatal(err)
	}

	constraints, err := NewScenarioConstraints(1000, 2)
	if err != nil {
		t.Fatal(err)
	}

	plan, err := NewScenarioPlanEvidence(
		"concurrent",
		[]PlannedLogicalEvent{event},
		[]PlannedStep{step1, step2},
		[]ConcurrencyGroup{group},
		constraints,
	)
	if err != nil {
		t.Fatal(err)
	}

	deliveries := map[model.DeliveryID]*deliveryLifecycle{
		"delivery-1": {
			scenarioID:          "scenario-1",
			eventID:             "event-1",
			attempt:             1,
			step:                1,
			started:             true,
			terminal:            true,
			terminalType:        EventDeliveryCompleted,
			adapterElapsedStart: 0,
			adapterElapsedEnd:   50,
			hasAdapterInterval:  true,
		},
		"delivery-2": {
			scenarioID:          "scenario-1",
			eventID:             "event-1",
			attempt:             1,
			step:                2,
			started:             true,
			terminal:            true,
			terminalType:        EventDeliveryCompleted,
			adapterElapsedStart: 50,
			adapterElapsedEnd:   100,
			hasAdapterInterval:  true,
		},
	}

	return &collectorState{
			deliveries: deliveries,
		}, &scenarioLifecycle{
			planned: true,
			started: true,
			plan:    plan,
		}
}

func TestSkippedScenarioWithoutOverlapMeasurements(t *testing.T) {
	state, scenario := newConcurrencyLifecycleFixture(t)
	state.deliveries = make(map[model.DeliveryID]*deliveryLifecycle)
	scenario.started = false

	payload, err := NewScenarioCompletedPayload(
		model.ScenarioSkipped,
		2, 0, 0, 0, 0, 0, 2,
		nil,
		nil,
		nil,
	)
	if err != nil {
		t.Fatal(err)
	}

	if err := state.validateScenarioCompletion("scenario-1", scenario, payload); err != nil {
		t.Fatalf("skipped scenario without measurements rejected: %v", err)
	}
}

func TestSkippedScenarioWithOverlapMeasurementsRejected(t *testing.T) {
	state, scenario := newConcurrencyLifecycleFixture(t)
	state.deliveries = make(map[model.DeliveryID]*deliveryLifecycle)
	scenario.started = false

	measurement, err := NewOverlapMeasurement("group-1", 2, 100)
	if err != nil {
		t.Fatal(err)
	}

	payload, err := NewScenarioCompletedPayload(
		model.ScenarioSkipped,
		2, 0, 0, 0, 0, 0, 2,
		[]OverlapMeasurement{measurement},
		nil,
		nil,
	)
	if err != nil {
		t.Fatal(err)
	}

	if err := state.validateScenarioCompletion("scenario-1", scenario, payload); err == nil {
		t.Fatal("expected skipped scenario with overlap measurements to be rejected")
	}
}

func TestStartedScenarioWithoutOverlapMeasurementRejected(t *testing.T) {
	state, scenario := newConcurrencyLifecycleFixture(t)

	payload, err := NewScenarioCompletedPayload(
		model.ScenarioPassed,
		2, 0, 0, 0, 0, 0, 2,
		nil,
		nil,
		nil,
	)
	if err != nil {
		t.Fatal(err)
	}

	if err := state.validateScenarioCompletion("scenario-1", scenario, payload); err == nil {
		t.Fatal("expected missing concurrency measurement to be rejected")
	}
}

func TestInsufficientOverlapAcceptedWithErrorStatus(t *testing.T) {
	state, scenario := newConcurrencyLifecycleFixture(t)

	measurement, err := NewOverlapMeasurement("group-1", 1, 0)
	if err != nil {
		t.Fatal(err)
	}

	payload, err := NewScenarioCompletedPayload(
		model.ScenarioError,
		2, 2, 2, 2, 0, 0, 0,
		[]OverlapMeasurement{measurement},
		[]string{"INSUFFICIENT_OVERLAP"},
		nil,
	)
	if err != nil {
		t.Fatal(err)
	}

	if err := state.validateScenarioCompletion("scenario-1", scenario, payload); err != nil {
		t.Fatalf("insufficient overlap with ERROR status rejected: %v", err)
	}
}

func TestCollectorRejectsFabricatedOverlapMeasurement(t *testing.T) {
	state, scenario := newConcurrencyLifecycleFixture(t)

	measurement, err := NewOverlapMeasurement("group-1", 2, 100)
	if err != nil {
		t.Fatal(err)
	}

	payload, err := NewScenarioCompletedPayload(
		model.ScenarioError,
		2, 2, 2, 2, 0, 0, 0,
		[]OverlapMeasurement{measurement},
		[]string{"INSUFFICIENT_OVERLAP"},
		nil,
	)
	if err != nil {
		t.Fatal(err)
	}

	if err := state.validateScenarioCompletion("scenario-1", scenario, payload); err == nil {
		t.Fatal("expected fabricated overlap measurement to be rejected")
	}
}

func TestCollectorAcceptsMeasuredOverlapFromDeliveryIntervals(t *testing.T) {
	state, scenario := newConcurrencyLifecycleFixture(t)

	for _, id := range []model.DeliveryID{"delivery-1", "delivery-2"} {
		delivery := state.deliveries[id]
		delivery.adapterElapsedStart = 0
		delivery.adapterElapsedEnd = 100
	}

	measurement, err := NewOverlapMeasurement("group-1", 2, 100)
	if err != nil {
		t.Fatal(err)
	}

	payload, err := NewScenarioCompletedPayload(
		model.ScenarioPassed,
		2, 2, 2, 2, 0, 0, 0,
		[]OverlapMeasurement{measurement},
		nil,
		nil,
	)
	if err != nil {
		t.Fatal(err)
	}

	if err := state.validateScenarioCompletion("scenario-1", scenario, payload); err != nil {
		t.Fatalf("valid measured overlap rejected: %v", err)
	}
}
