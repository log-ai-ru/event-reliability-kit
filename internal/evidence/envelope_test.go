package evidence

import (
	"testing"
	"time"

	"github.com/log-ai-ru/event-reliability-kit/internal/model"
)

func TestEnvelopeContextDefensiveCopies(t *testing.T) {
	scenarioID := model.ScenarioID("scenario-1")
	targetID := model.TargetID("target-1")
	eventID := model.EventID("event-1")
	deliveryID := model.DeliveryID("delivery-1")

	context, err := NewEnvelopeContext(&scenarioID, &targetID, &eventID, &deliveryID)
	if err != nil {
		t.Fatal(err)
	}

	scenarioID = "changed"
	targetID = "changed"
	eventID = "changed"
	deliveryID = "changed"

	gotScenario, ok := context.ScenarioID()
	if !ok || gotScenario != "scenario-1" {
		t.Fatal("scenario ID was not copied")
	}
	gotTarget, ok := context.TargetID()
	if !ok || gotTarget != "target-1" {
		t.Fatal("target ID was not copied")
	}
	gotEvent, ok := context.EventID()
	if !ok || gotEvent != "event-1" {
		t.Fatal("event ID was not copied")
	}
	gotDelivery, ok := context.DeliveryID()
	if !ok || gotDelivery != "delivery-1" {
		t.Fatal("delivery ID was not copied")
	}
}

func TestEvidenceEventRejectsInvalidConstruction(t *testing.T) {
	now := time.Now().UTC()

	tests := []struct {
		name     string
		sequence uint64
		time     time.Time
		payload  EventPayload
	}{
		{name: "zero sequence", sequence: 0, time: now, payload: NewScenarioStartedPayload()},
		{name: "zero timestamp", sequence: 1, time: time.Time{}, payload: NewScenarioStartedPayload()},
		{name: "nil payload", sequence: 1, time: now},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			_, err := newEvidenceEvent(
				test.sequence,
				test.time,
				0,
				EnvelopeContext{},
				test.payload,
			)
			if err == nil {
				t.Fatal("expected invalid event rejection")
			}
		})
	}
}
