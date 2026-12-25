package evidence

import (
	"testing"

	"github.com/log-ai-ru/event-reliability-kit/internal/model"
)

func startFaultInjectionTestDelivery(
	t *testing.T,
	collector *Collector,
	context EnvelopeContext,
	eventID model.EventID,
	deliveryID model.DeliveryID,
) {
	t.Helper()

	payload, err := NewDeliveryStartedPayload(1, 1, 0)
	if err != nil {
		t.Fatal(err)
	}
	if err := appendDeliveryTestEvent(t, collector, context, eventID, deliveryID, payload); err != nil {
		t.Fatal(err)
	}
}

func appendFaultInjectionTestEvent(
	t *testing.T,
	collector *Collector,
	context EnvelopeContext,
	eventID model.EventID,
	deliveryID model.DeliveryID,
) error {
	t.Helper()

	payload, err := NewFaultInjectionRecordedPayload()
	if err != nil {
		t.Fatal(err)
	}
	return appendDeliveryTestEvent(t, collector, context, eventID, deliveryID, payload)
}

func TestCollectorAcceptsFaultInjectionForStartedAmbiguousAckDelivery(t *testing.T) {
	collector, context, eventID, deliveryID :=
		newDeliveryTestCollectorForScenario(t, "ambiguous-ack")

	startFaultInjectionTestDelivery(t, collector, context, eventID, deliveryID)

	if err := appendFaultInjectionTestEvent(t, collector, context, eventID, deliveryID); err != nil {
		t.Fatalf("valid fault injection rejected: %v", err)
	}

	if got := len(collector.Events()); got != 5 {
		t.Fatalf("unexpected evidence event count: got %d, want 5", got)
	}
}

func TestCollectorRejectsFaultInjectionForWrongScenario(t *testing.T) {
	collector, context, eventID, deliveryID := newDeliveryTestCollector(t)

	startFaultInjectionTestDelivery(t, collector, context, eventID, deliveryID)

	if err := appendFaultInjectionTestEvent(t, collector, context, eventID, deliveryID); err == nil {
		t.Fatal("fault injection accepted for duplicate scenario")
	}
}

func TestCollectorRejectsFaultInjectionBeforeDeliveryStarted(t *testing.T) {
	collector, context, eventID, deliveryID :=
		newDeliveryTestCollectorForScenario(t, "ambiguous-ack")

	if err := appendFaultInjectionTestEvent(t, collector, context, eventID, deliveryID); err == nil {
		t.Fatal("fault injection accepted before delivery started")
	}
}

func TestCollectorRejectsFaultInjectionAfterDeliveryCompleted(t *testing.T) {
	collector, context, eventID, deliveryID :=
		newDeliveryTestCollectorForScenario(t, "ambiguous-ack")

	startFaultInjectionTestDelivery(t, collector, context, eventID, deliveryID)

	completed, err := NewDeliveryCompletedPayload(
		model.TransportOutcomeUnknown,
		nil, nil, nil, nil,
		model.ResponseMetadata{},
		nil,
	)
	if err != nil {
		t.Fatal(err)
	}

	if err := appendDeliveryTestEvent(t, collector, context, eventID, deliveryID, completed); err != nil {
		t.Fatal(err)
	}

	if err := appendFaultInjectionTestEvent(t, collector, context, eventID, deliveryID); err == nil {
		t.Fatal("fault injection accepted after delivery completed")
	}
}

func TestCollectorRejectsDuplicateFaultInjection(t *testing.T) {
	collector, context, eventID, deliveryID :=
		newDeliveryTestCollectorForScenario(t, "ambiguous-ack")

	startFaultInjectionTestDelivery(t, collector, context, eventID, deliveryID)

	if err := appendFaultInjectionTestEvent(t, collector, context, eventID, deliveryID); err != nil {
		t.Fatal(err)
	}

	if err := appendFaultInjectionTestEvent(t, collector, context, eventID, deliveryID); err == nil {
		t.Fatal("duplicate fault injection accepted")
	}
}

func TestCollectorRejectsFaultInjectionWithMismatchedEventID(t *testing.T) {
	collector, context, eventID, deliveryID :=
		newDeliveryTestCollectorForScenario(t, "ambiguous-ack")

	startFaultInjectionTestDelivery(t, collector, context, eventID, deliveryID)

	wrongEventID := model.EventID("event-2")
	if err := appendFaultInjectionTestEvent(t, collector, context, wrongEventID, deliveryID); err == nil {
		t.Fatal("fault injection with mismatched event ID accepted")
	}
}
