package evidence

import (
	"github.com/log-ai-ru/event-reliability-kit/internal/model"
	"testing"
	"time"
)

func TestCollectorRequiresRunStartedFirst(t *testing.T) {
	origin := time.Now()
	collector, err := NewCollector(origin, func() time.Time {
		return origin.Add(time.Millisecond)
	})
	if err != nil {
		t.Fatal(err)
	}

	command, err := NewAppendCommand(
		EnvelopeContext{},
		NewScenarioStartedPayload(),
	)
	if err != nil {
		t.Fatal(err)
	}

	if _, err := collector.Append(command); err == nil {
		t.Fatal("expected rejection before RunStarted")
	}

	if events := collector.Events(); len(events) != 0 {
		t.Fatalf("rejected append changed evidence: got %d events", len(events))
	}
}

func TestCollectorRejectsRunFinalizedAppend(t *testing.T) {
	origin := time.Now()
	collector, err := NewCollector(origin, func() time.Time {
		return origin.Add(time.Millisecond)
	})
	if err != nil {
		t.Fatal(err)
	}

	payload, err := newRunFinalizedPayload(
		"ERROR",
		1,
		RunSummary{},
	)
	if err != nil {
		t.Fatal(err)
	}

	command, err := NewAppendCommand(EnvelopeContext{}, payload)
	if err != nil {
		t.Fatal(err)
	}

	if _, err := collector.Append(command); err == nil {
		t.Fatal("expected RunFinalized append rejection")
	}

	if len(collector.Events()) != 0 {
		t.Fatal("rejected append changed evidence")
	}
}

func TestCollectorRejectsAppendAfterFinalization(t *testing.T) {
	origin := time.Now()
	collector, err := NewCollector(origin, func() time.Time {
		return origin.Add(time.Millisecond)
	})
	if err != nil {
		t.Fatal(err)
	}

	collector.mu.Lock()
	collector.finalized = true
	collector.mu.Unlock()

	command, err := NewAppendCommand(
		EnvelopeContext{},
		NewScenarioStartedPayload(),
	)
	if err != nil {
		t.Fatal(err)
	}

	if _, err := collector.Append(command); err == nil {
		t.Fatal("expected append rejection after finalization")
	}
}

func TestCollectorAppendAssignsSequenceAndElapsed(t *testing.T) {
	origin := time.Now()
	times := []time.Time{
		origin.Add(10 * time.Millisecond),
		origin.Add(25 * time.Millisecond),
	}
	index := 0

	collector, err := NewCollector(origin, func() time.Time {
		value := times[index]
		index++
		return value
	})
	if err != nil {
		t.Fatal(err)
	}

	payload, err := NewRunStartedPayload(
		"test-suite",
		"1.0.0",
		"test-digest",
		"test-binary",
		42,
		EffectiveRunConfig{},
	)
	if err == nil {
		t.Fatal("expected invalid effective config rejection")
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
	payload, err = NewRunStartedPayload(
		"test-suite",
		"1.0.0",
		"test-digest",
		"test-binary",
		42,
		config,
	)
	if err != nil {
		t.Fatal(err)
	}

	command, err := NewAppendCommand(EnvelopeContext{}, payload)
	if err != nil {
		t.Fatal(err)
	}
	first, err := collector.Append(command)
	if err != nil {
		t.Fatal(err)
	}

	if first.Sequence() != 1 {
		t.Fatalf("first sequence = %d, want 1", first.Sequence())
	}
	if first.ElapsedNS() != uint64(10*time.Millisecond) {
		t.Fatalf("first elapsed = %d", first.ElapsedNS())
	}
	if first.RecordedAtUTC().Location() != time.UTC {
		t.Fatal("recorded timestamp is not UTC")
	}

	if _, err := collector.Append(command); err == nil {
		t.Fatal("expected duplicate RunStarted rejection")
	}

	events := collector.Events()
	if len(events) != 1 {
		t.Fatalf("rejected append changed evidence: got %d events", len(events))
	}
}

func TestValidateEventContext(t *testing.T) {
	newContext := func(scenarioID *model.ScenarioID, targetID *model.TargetID, eventID *model.EventID, deliveryID *model.DeliveryID) EnvelopeContext {
		context, err := NewEnvelopeContext(scenarioID, targetID, eventID, deliveryID)
		if err != nil {
			t.Fatalf("newContext() error: %v", err)
		}
		return context
	}

	scenarioID := model.ScenarioID("scenario-1")
	eventID := model.EventID("event-1")
	deliveryID := model.DeliveryID("delivery-1")
	targetID := model.TargetID("target-1")

	tests := []struct {
		name      string
		eventType EventType
		context   EnvelopeContext
		wantError bool
	}{
		{
			name:      "run started without identifiers",
			eventType: EventRunStarted,
			context:   newContext(nil, nil, nil, nil),
		},
		{
			name:      "run started rejects identifiers",
			eventType: EventRunStarted,
			context:   newContext(&scenarioID, nil, nil, nil),
			wantError: true,
		},
		{
			name:      "scenario planned requires scenario",
			eventType: EventScenarioPlanned,
			context:   newContext(nil, nil, nil, nil),
			wantError: true,
		},
		{
			name:      "scenario planned accepts scenario",
			eventType: EventScenarioPlanned,
			context:   newContext(&scenarioID, nil, nil, nil),
		},
		{
			name:      "delivery started requires all identifiers",
			eventType: EventDeliveryStarted,
			context:   newContext(&scenarioID, nil, &eventID, &deliveryID),
		},
		{
			name:      "delivery started rejects missing delivery",
			eventType: EventDeliveryStarted,
			context:   newContext(&scenarioID, nil, &eventID, nil),
			wantError: true,
		},
		{
			name:      "observation accepts target",
			eventType: EventObservationRecorded,
			context:   newContext(nil, &targetID, nil, nil),
		},
		{
			name:      "observation rejects delivery identifiers",
			eventType: EventObservationRecorded,
			context:   newContext(&scenarioID, nil, &eventID, nil),
			wantError: true,
		},
		{
			name:      "invariant accepts scenario",
			eventType: EventInvariantEvaluated,
			context:   newContext(&scenarioID, nil, nil, nil),
		},
		{
			name:      "invariant rejects delivery identifiers",
			eventType: EventInvariantEvaluated,
			context:   newContext(&scenarioID, nil, nil, &deliveryID),
			wantError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validateEventContext(tt.eventType, tt.context)
			if (err != nil) != tt.wantError {
				t.Fatalf("validateEventContext() error = %v, wantError %v", err, tt.wantError)
			}
		})
	}
}

func TestCollectorScenarioLifecycle(t *testing.T) {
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
	plan, err := NewScenarioPlanEvidence("duplicate",
		[]PlannedLogicalEvent{logicalEvent},
		[]PlannedStep{step}, nil, constraints)
	if err != nil {
		t.Fatal(err)
	}
	plannedPayload, err := NewScenarioPlannedPayload(model.NewJSONNull(), plan)
	if err != nil {
		t.Fatal(err)
	}
	context, err := NewEnvelopeContext(&scenarioID, nil, nil, nil)
	if err != nil {
		t.Fatal(err)
	}

	appendEvent := func(payload EventPayload) error {
		command, err := NewAppendCommand(context, payload)
		if err != nil {
			return err
		}
		_, err = collector.Append(command)
		return err
	}

	tests := []struct {
		name      string
		events    []EventPayload
		wantError bool
	}{
		{"start without plan", []EventPayload{NewScenarioStartedPayload()}, true},
		{"plan then start", []EventPayload{plannedPayload, NewScenarioStartedPayload()}, false},
		{"duplicate plan", []EventPayload{plannedPayload, plannedPayload}, true},
		{"duplicate start", []EventPayload{plannedPayload, NewScenarioStartedPayload(), NewScenarioStartedPayload()}, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Each case gets an independent collector.
			c, err := NewCollector(origin, func() time.Time {
				return origin.Add(time.Millisecond)
			})
			if err != nil {
				t.Fatal(err)
			}
			if _, err := c.Append(runCommand); err != nil {
				t.Fatal(err)
			}

			var lastErr error
			for _, payload := range tt.events {
				command, err := NewAppendCommand(context, payload)
				if err != nil {
					t.Fatal(err)
				}
				_, lastErr = c.Append(command)
				if lastErr != nil {
					break
				}
			}
			if (lastErr != nil) != tt.wantError {
				t.Fatalf("Append() error = %v, wantError %v", lastErr, tt.wantError)
			}
		})
	}

	_ = appendEvent
}
