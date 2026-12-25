package model

import "errors"

type EventID string
type DeliveryID string
type TargetID string

type LogicalEvent struct {
	id      EventID
	version uint64
	payload JSONValue
}

func NewLogicalEvent(id EventID, version uint64, payload JSONValue) (LogicalEvent, error) {
	if id == "" {
		return LogicalEvent{}, errors.New("event ID must not be empty")
	}
	if version == 0 {
		return LogicalEvent{}, errors.New("event version must be greater than zero")
	}
	if !payload.IsValid() {
		return LogicalEvent{}, errors.New("event payload is invalid")
	}
	return LogicalEvent{id: id, version: version, payload: cloneJSONValue(payload)}, nil
}

func (e LogicalEvent) ID() EventID {
	return e.id
}

func (e LogicalEvent) Version() uint64 {
	return e.version
}

func (e LogicalEvent) Payload() JSONValue {
	return cloneJSONValue(e.payload)
}

type DeliveryAttempt struct {
	id            DeliveryID
	eventID       EventID
	attemptNumber uint64
}

func NewDeliveryAttempt(id DeliveryID, eventID EventID, attemptNumber uint64) (DeliveryAttempt, error) {
	if id == "" || eventID == "" {
		return DeliveryAttempt{}, errors.New("delivery ID and event ID are required")
	}
	if attemptNumber == 0 {
		return DeliveryAttempt{}, errors.New("attempt number must be greater than zero")
	}
	return DeliveryAttempt{id: id, eventID: eventID, attemptNumber: attemptNumber}, nil
}

func (a DeliveryAttempt) ID() DeliveryID {
	return a.id
}

func (a DeliveryAttempt) EventID() EventID {
	return a.eventID
}

func (a DeliveryAttempt) AttemptNumber() uint64 {
	return a.attemptNumber
}

type DeliveryCommand struct {
	logicalEvent LogicalEvent
	attempt      DeliveryAttempt
	targetID     TargetID
}

func NewDeliveryCommand(event LogicalEvent, attempt DeliveryAttempt, targetID TargetID) (DeliveryCommand, error) {
	if event.id == "" || event.version == 0 || !event.payload.IsValid() {
		return DeliveryCommand{}, errors.New("logical event is invalid")
	}
	if attempt.id == "" || attempt.eventID == "" || attempt.attemptNumber == 0 {
		return DeliveryCommand{}, errors.New("delivery attempt is invalid")
	}
	if targetID == "" {
		return DeliveryCommand{}, errors.New("target ID must not be empty")
	}
	if attempt.eventID != event.id {
		return DeliveryCommand{}, errors.New("delivery event ID mismatch")
	}

	return DeliveryCommand{
		logicalEvent: LogicalEvent{
			id:      event.id,
			version: event.version,
			payload: cloneJSONValue(event.payload),
		},
		attempt:  attempt,
		targetID: targetID,
	}, nil
}

func (c DeliveryCommand) LogicalEvent() LogicalEvent {
	return LogicalEvent{
		id:      c.logicalEvent.id,
		version: c.logicalEvent.version,
		payload: cloneJSONValue(c.logicalEvent.payload),
	}
}

func (c DeliveryCommand) Attempt() DeliveryAttempt {
	return c.attempt
}

func (c DeliveryCommand) TargetID() TargetID {
	return c.targetID
}
