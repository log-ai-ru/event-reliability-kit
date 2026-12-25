package evidence

import (
	"testing"

	"github.com/log-ai-ru/event-reliability-kit/internal/model"
)

func newObservationTestCollector(t *testing.T) (*Collector, EnvelopeContext) {
	t.Helper()

	collector, _, _, _ := newDeliveryTestCollector(t)

	targetID := model.TargetID("target-1")
	context, err := NewEnvelopeContext(nil, &targetID, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	return collector, context
}

func newObservationTestPayload(t *testing.T, phase model.ObservationPhase) ObservationRecordedPayload {
	t.Helper()

	state := model.NewJSONNull()
	payload, err := NewObservationRecordedPayload(
		phase,
		model.ObservationAcquired,
		nil,
		&state,
		nil,
		0,
		"",
	)
	if err != nil {
		t.Fatal(err)
	}
	return payload
}

func appendObservationTestEvent(t *testing.T, collector *Collector, context EnvelopeContext, payload ObservationRecordedPayload) error {
	t.Helper()

	command, err := NewAppendCommand(context, payload)
	if err != nil {
		t.Fatal(err)
	}
	_, err = collector.Append(command)
	return err
}

func TestCollectorObservationRequiresTargetID(t *testing.T) {
	collector, _ := newObservationTestCollector(t)
	context, err := NewEnvelopeContext(nil, nil, nil, nil)
	if err != nil {
		t.Fatal(err)
	}

	err = appendObservationTestEvent(
		t,
		collector,
		context,
		newObservationTestPayload(t, model.ObservationInitial),
	)
	if err == nil {
		t.Fatal("expected missing target ID rejection")
	}
	if got := len(collector.Events()); got != 3 {
		t.Fatalf("rejected observation changed event count: got %d", got)
	}
}

func TestCollectorRejectsDuplicateObservationPhase(t *testing.T) {
	tests := []struct {
		name  string
		phase model.ObservationPhase
	}{
		{name: "initial", phase: model.ObservationInitial},
		{name: "final", phase: model.ObservationFinal},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			collector, context := newObservationTestCollector(t)
			payload := newObservationTestPayload(t, test.phase)

			if err := appendObservationTestEvent(t, collector, context, payload); err != nil {
				t.Fatal(err)
			}

			before := len(collector.Events())
			if err := appendObservationTestEvent(t, collector, context, payload); err == nil {
				t.Fatal("expected duplicate observation rejection")
			}
			if got := len(collector.Events()); got != before {
				t.Fatalf("rejected observation changed event count: got %d, want %d", got, before)
			}
		})
	}
}

func TestCollectorObservationPhasesAreIndependentPerTarget(t *testing.T) {
	collector, context := newObservationTestCollector(t)

	if err := appendObservationTestEvent(t, collector, context, newObservationTestPayload(t, model.ObservationInitial)); err != nil {
		t.Fatal(err)
	}
	if err := appendObservationTestEvent(t, collector, context, newObservationTestPayload(t, model.ObservationFinal)); err != nil {
		t.Fatal(err)
	}

	otherTarget := model.TargetID("target-2")
	otherContext, err := NewEnvelopeContext(nil, &otherTarget, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	if err := appendObservationTestEvent(t, collector, otherContext, newObservationTestPayload(t, model.ObservationInitial)); err != nil {
		t.Fatal(err)
	}
	if err := appendObservationTestEvent(t, collector, otherContext, newObservationTestPayload(t, model.ObservationFinal)); err != nil {
		t.Fatal(err)
	}

	if got := len(collector.Events()); got != 7 {
		t.Fatalf("unexpected event count: got %d, want 7", got)
	}
}
