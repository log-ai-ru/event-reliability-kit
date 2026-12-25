package model

import "testing"

func TestNewLogicalEvent(t *testing.T) {
	payload := NewJSONString("test")

	event, err := NewLogicalEvent(EventID("event-1"), 1, payload)
	if err != nil {
		t.Fatal(err)
	}

	if event.ID() != EventID("event-1") {
		t.Fatalf("unexpected event ID: %q", event.ID())
	}
	if event.Version() != 1 {
		t.Fatalf("unexpected version: %d", event.Version())
	}
	if got, ok := event.Payload().StringValue(); !ok || got != "test" {
		t.Fatalf("unexpected payload: %q", got)
	}
}

func TestNewLogicalEventRejectsInvalidInput(t *testing.T) {
	tests := []struct {
		name    string
		id      EventID
		version uint64
		payload JSONValue
	}{
		{"empty ID", "", 1, NewJSONNull()},
		{"zero version", "event-1", 0, NewJSONNull()},
		{"invalid payload", "event-1", 1, JSONValue{}},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if _, err := NewLogicalEvent(test.id, test.version, test.payload); err == nil {
				t.Fatal("expected constructor error")
			}
		})
	}
}

func TestLogicalEventPayloadIsDefensivelyCopied(t *testing.T) {
	payload, err := NewJSONArray([]JSONValue{NewJSONString("original")})
	if err != nil {
		t.Fatal(err)
	}

	event, err := NewLogicalEvent("event-1", 1, payload)
	if err != nil {
		t.Fatal(err)
	}

	returned := event.Payload()
	elements := returned.Elements()
	elements[0] = NewJSONString("modified")

	original := event.Payload().Elements()
	got, _ := original[0].StringValue()

	if got != "original" {
		t.Fatalf("payload was modified: %q", got)
	}
}

func TestNewDeliveryAttempt(t *testing.T) {
	attempt, err := NewDeliveryAttempt("delivery-1", "event-1", 1)
	if err != nil {
		t.Fatal(err)
	}

	if attempt.ID() != "delivery-1" {
		t.Fatalf("unexpected delivery ID: %q", attempt.ID())
	}
	if attempt.EventID() != "event-1" {
		t.Fatalf("unexpected event ID: %q", attempt.EventID())
	}
	if attempt.AttemptNumber() != 1 {
		t.Fatalf("unexpected attempt number: %d", attempt.AttemptNumber())
	}
}

func TestNewDeliveryAttemptRejectsInvalidInput(t *testing.T) {
	tests := []struct {
		name          string
		id            DeliveryID
		eventID       EventID
		attemptNumber uint64
	}{
		{"empty delivery ID", "", "event-1", 1},
		{"empty event ID", "delivery-1", "", 1},
		{"zero attempt number", "delivery-1", "event-1", 0},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if _, err := NewDeliveryAttempt(test.id, test.eventID, test.attemptNumber); err == nil {
				t.Fatal("expected constructor error")
			}
		})
	}
}

func TestNewDeliveryCommand(t *testing.T) {
	event, err := NewLogicalEvent("event-1", 1, NewJSONString("payload"))
	if err != nil {
		t.Fatal(err)
	}

	attempt, err := NewDeliveryAttempt("delivery-1", event.ID(), 1)
	if err != nil {
		t.Fatal(err)
	}

	command, err := NewDeliveryCommand(event, attempt, "target-1")
	if err != nil {
		t.Fatal(err)
	}

	if command.LogicalEvent().ID() != event.ID() {
		t.Fatal("logical event ID mismatch")
	}
	if command.Attempt().ID() != attempt.ID() {
		t.Fatal("delivery attempt mismatch")
	}
	if command.TargetID() != "target-1" {
		t.Fatalf("unexpected target ID: %q", command.TargetID())
	}
}

func TestNewDeliveryCommandRejectsInvalidInput(t *testing.T) {
	event, err := NewLogicalEvent("event-1", 1, NewJSONNull())
	if err != nil {
		t.Fatal(err)
	}

	mismatchedAttempt, err := NewDeliveryAttempt("delivery-1", "another-event", 1)
	if err != nil {
		t.Fatal(err)
	}

	validAttempt, err := NewDeliveryAttempt("delivery-2", "event-1", 1)
	if err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		name    string
		event   LogicalEvent
		attempt DeliveryAttempt
		target  TargetID
	}{
		{"invalid event", LogicalEvent{}, validAttempt, "target-1"},
		{"invalid attempt", event, DeliveryAttempt{}, "target-1"},
		{"empty target", event, validAttempt, ""},
		{"event ID mismatch", event, mismatchedAttempt, "target-1"},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if _, err := NewDeliveryCommand(test.event, test.attempt, test.target); err == nil {
				t.Fatal("expected constructor error")
			}
		})
	}
}

func TestDeliveryCommandReturnsIndependentLogicalEvent(t *testing.T) {
	payload, err := NewJSONArray([]JSONValue{NewJSONString("original")})
	if err != nil {
		t.Fatal(err)
	}

	event, err := NewLogicalEvent("event-1", 1, payload)
	if err != nil {
		t.Fatal(err)
	}

	attempt, err := NewDeliveryAttempt("delivery-1", "event-1", 1)
	if err != nil {
		t.Fatal(err)
	}

	command, err := NewDeliveryCommand(event, attempt, "target-1")
	if err != nil {
		t.Fatal(err)
	}

	returned := command.LogicalEvent()
	elements := returned.Payload().Elements()
	elements[0] = NewJSONString("modified")

	got, _ := command.LogicalEvent().Payload().Elements()[0].StringValue()
	if got != "original" {
		t.Fatalf("command payload was modified: %q", got)
	}
}
