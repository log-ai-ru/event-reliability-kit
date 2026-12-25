package evidence

import (
	"testing"

	"github.com/log-ai-ru/event-reliability-kit/internal/model"
)

func prepareFinalizableCollector(t *testing.T) *Collector {
	t.Helper()

	collector, scenarioContext, eventID, deliveryID := newDeliveryTestCollector(t)

	started, err := NewDeliveryStartedPayload(1, 1, 0)
	if err != nil {
		t.Fatal(err)
	}
	if err := appendDeliveryTestEvent(t, collector, scenarioContext, eventID, deliveryID, started); err != nil {
		t.Fatal(err)
	}

	status := 200
	completed, err := NewDeliveryCompletedPayload(
		model.TransportResponseReceived,
		nil, nil, nil,
		&status,
		model.ResponseMetadata{},
		nil,
	)
	if err != nil {
		t.Fatal(err)
	}
	if err := appendDeliveryTestEvent(t, collector, scenarioContext, eventID, deliveryID, completed); err != nil {
		t.Fatal(err)
	}

	scenarioID, _ := scenarioContext.ScenarioID()
	scenarioOnlyContext, err := NewEnvelopeContext(&scenarioID, nil, nil, nil)
	if err != nil {
		t.Fatal(err)
	}

	scenarioCompleted, err := NewScenarioCompletedPayload(
		model.ScenarioPassed,
		1, 1, 1, 1, 0, 0, 0,
		nil, nil, nil,
	)
	if err != nil {
		t.Fatal(err)
	}
	appendCommand, err := NewAppendCommand(scenarioOnlyContext, scenarioCompleted)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := collector.Append(appendCommand); err != nil {
		t.Fatal(err)
	}

	_, observationContext := newObservationTestCollector(t)
	for _, phase := range []model.ObservationPhase{
		model.ObservationInitial,
		model.ObservationFinal,
	} {
		if err := appendObservationTestEvent(
			t,
			collector,
			observationContext,
			newObservationTestPayload(t, phase),
		); err != nil {
			t.Fatal(err)
		}
	}

	return collector
}

func TestCollectorFinalizeCreatesSnapshot(t *testing.T) {
	collector := prepareFinalizableCollector(t)

	request, err := NewFinalizationRequest(model.ExperimentPass)
	if err != nil {
		t.Fatal(err)
	}

	snapshot, err := collector.Finalize(request)
	if err != nil {
		t.Fatal(err)
	}

	events := snapshot.Events()
	if len(events) == 0 {
		t.Fatal("snapshot contains no events")
	}

	last := events[len(events)-1]
	if last.Type() != EventRunFinalized {
		t.Fatalf("last event type = %q, want %q", last.Type(), EventRunFinalized)
	}

	if last.Sequence() != uint64(len(events)) {
		t.Fatalf("final sequence = %d, want %d", last.Sequence(), len(events))
	}

	if len(snapshot.CanonicalJSON()) == 0 {
		t.Fatal("snapshot canonical JSON is empty")
	}
	if snapshot.EvidenceDigest() == "" {
		t.Fatal("snapshot evidence digest is empty")
	}

	if got := len(collector.Events()); got != len(events) {
		t.Fatalf("collector event count = %d, snapshot event count = %d", got, len(events))
	}

	if _, err := collector.Finalize(request); err == nil {
		t.Fatal("expected second finalization to fail")
	}
}

func TestCollectorFinalizeFailureIsAtomic(t *testing.T) {
	collector := prepareFinalizableCollector(t)
	before := len(collector.Events())

	wrongRequest, err := NewFinalizationRequest(model.ExperimentFail)
	if err != nil {
		t.Fatal(err)
	}

	if _, err := collector.Finalize(wrongRequest); err == nil {
		t.Fatal("expected experiment status mismatch")
	}

	if got := len(collector.Events()); got != before {
		t.Fatalf("failed finalization changed event count: got %d, want %d", got, before)
	}

	correctRequest, err := NewFinalizationRequest(model.ExperimentPass)
	if err != nil {
		t.Fatal(err)
	}

	if _, err := collector.Finalize(correctRequest); err != nil {
		t.Fatalf("finalization after rejected request failed: %v", err)
	}
}

func TestCollectorEnforcesMaxEventsIncludingFinalized(t *testing.T) {
	collector := prepareFinalizableCollector(t)

	collector.mu.Lock()
	runStarted := collector.events[0].payload.(RunStartedPayload)
	limits, err := NewEffectiveLimits(
		runStarted.EffectiveConfig().Limits().RunTimeoutNS(),
		runStarted.EffectiveConfig().Limits().ConnectionTimeoutNS(),
		runStarted.EffectiveConfig().Limits().RequestTimeoutNS(),
		runStarted.EffectiveConfig().Limits().ObservationTimeoutNS(),
		runStarted.EffectiveConfig().Limits().MaxPayloadBytes(),
		runStarted.EffectiveConfig().Limits().MaxResponseBytes(),
		runStarted.EffectiveConfig().Limits().MaxObservationBytes(),
		uint64(len(collector.events)),
		runStarted.EffectiveConfig().Limits().MaxConcurrentRequests(),
		runStarted.EffectiveConfig().Limits().MaxRedirects(),
		runStarted.EffectiveConfig().Limits().MaxOracleOutputBytes(),
		runStarted.EffectiveConfig().Limits().MaxReportBytes(),
	)
	if err != nil {
		collector.mu.Unlock()
		t.Fatal(err)
	}
	config, err := NewEffectiveRunConfig(
		limits,
		runStarted.EffectiveConfig().NetworkPolicy(),
		runStarted.EffectiveConfig().Execution(),
	)
	if err != nil {
		collector.mu.Unlock()
		t.Fatal(err)
	}
	updatedRunStarted, err := NewRunStartedPayload(
		runStarted.SuiteID(),
		runStarted.SuiteVersion(),
		runStarted.SuiteDigest(),
		runStarted.BinaryVersion(),
		runStarted.Seed(),
		config,
	)
	if err != nil {
		collector.mu.Unlock()
		t.Fatal(err)
	}
	collector.events[0].payload = updatedRunStarted
	before := len(collector.events)
	collector.mu.Unlock()

	request, err := NewFinalizationRequest(model.ExperimentPass)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := collector.Finalize(request); err == nil {
		t.Fatal("expected finalization rejection because RunFinalized exceeds max_events")
	}
	if got := len(collector.Events()); got != before {
		t.Fatalf("rejected finalization changed event count: got %d, want %d", got, before)
	}
}
