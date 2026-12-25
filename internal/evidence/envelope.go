package evidence

import (
	"errors"
	"time"

	"github.com/log-ai-ru/event-reliability-kit/internal/model"
)

type EnvelopeContext struct {
	scenarioID *model.ScenarioID
	targetID   *model.TargetID
	eventID    *model.EventID
	deliveryID *model.DeliveryID
}

func NewEnvelopeContext(
	scenarioID *model.ScenarioID,
	targetID *model.TargetID,
	eventID *model.EventID,
	deliveryID *model.DeliveryID,
) (EnvelopeContext, error) {
	context := EnvelopeContext{}

	if scenarioID != nil {
		if *scenarioID == "" {
			return EnvelopeContext{}, errors.New("scenario ID must not be empty")
		}
		value := *scenarioID
		context.scenarioID = &value
	}
	if targetID != nil {
		if *targetID == "" {
			return EnvelopeContext{}, errors.New("target ID must not be empty")
		}
		value := *targetID
		context.targetID = &value
	}
	if eventID != nil {
		if *eventID == "" {
			return EnvelopeContext{}, errors.New("event ID must not be empty")
		}
		value := *eventID
		context.eventID = &value
	}
	if deliveryID != nil {
		if *deliveryID == "" {
			return EnvelopeContext{}, errors.New("delivery ID must not be empty")
		}
		value := *deliveryID
		context.deliveryID = &value
	}

	return context, nil
}

func (c EnvelopeContext) ScenarioID() (model.ScenarioID, bool) {
	if c.scenarioID == nil {
		return "", false
	}
	return *c.scenarioID, true
}

func (c EnvelopeContext) TargetID() (model.TargetID, bool) {
	if c.targetID == nil {
		return "", false
	}
	return *c.targetID, true
}

func (c EnvelopeContext) EventID() (model.EventID, bool) {
	if c.eventID == nil {
		return "", false
	}
	return *c.eventID, true
}

func (c EnvelopeContext) DeliveryID() (model.DeliveryID, bool) {
	if c.deliveryID == nil {
		return "", false
	}
	return *c.deliveryID, true
}

type EvidenceEvent struct {
	sequence      uint64
	recordedAtUTC time.Time
	elapsedNS     uint64
	context       EnvelopeContext
	payload       EventPayload
}

func newEvidenceEvent(
	sequence uint64,
	recordedAtUTC time.Time,
	elapsedNS uint64,
	context EnvelopeContext,
	payload EventPayload,
) (EvidenceEvent, error) {
	if sequence == 0 {
		return EvidenceEvent{}, errors.New("evidence sequence must be positive")
	}
	if recordedAtUTC.IsZero() || recordedAtUTC.Location() != time.UTC {
		return EvidenceEvent{}, errors.New("recorded timestamp must be UTC")
	}
	if payload == nil {
		return EvidenceEvent{}, errors.New("evidence payload is required")
	}
	if payload.eventType() == "" {
		return EvidenceEvent{}, errors.New("evidence payload has no event type")
	}

	return EvidenceEvent{
		sequence:      sequence,
		recordedAtUTC: recordedAtUTC,
		elapsedNS:     elapsedNS,
		context:       cloneEnvelopeContext(context),
		payload:       payload,
	}, nil
}

func cloneEnvelopeContext(context EnvelopeContext) EnvelopeContext {
	clone := EnvelopeContext{}
	if context.scenarioID != nil {
		value := *context.scenarioID
		clone.scenarioID = &value
	}
	if context.targetID != nil {
		value := *context.targetID
		clone.targetID = &value
	}
	if context.eventID != nil {
		value := *context.eventID
		clone.eventID = &value
	}
	if context.deliveryID != nil {
		value := *context.deliveryID
		clone.deliveryID = &value
	}
	return clone
}

func (e EvidenceEvent) Sequence() uint64 {
	return e.sequence
}

func (e EvidenceEvent) RecordedAtUTC() time.Time {
	return e.recordedAtUTC
}

func (e EvidenceEvent) ElapsedNS() uint64 {
	return e.elapsedNS
}

func (e EvidenceEvent) Context() EnvelopeContext {
	return cloneEnvelopeContext(e.context)
}

func (e EvidenceEvent) Payload() EventPayload {
	return e.payload
}

func (e EvidenceEvent) Type() EventType {
	if e.payload == nil {
		return ""
	}
	return e.payload.eventType()
}
