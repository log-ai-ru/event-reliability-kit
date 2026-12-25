package evidence

import (
	"errors"
	"sync"
	"time"
)

type Collector struct {
	mu        sync.Mutex
	events    []EvidenceEvent
	runOrigin time.Time
	clock     func() time.Time
	started   bool
	finalized bool
	state     collectorState
}

func NewCollector(runOrigin time.Time, clock func() time.Time) (*Collector, error) {
	if runOrigin.IsZero() {
		return nil, errors.New("run origin is required")
	}
	if clock == nil {
		return nil, errors.New("collector clock is required")
	}

	return &Collector{
		events:    make([]EvidenceEvent, 0),
		runOrigin: runOrigin,
		clock:     clock,
		state:     newCollectorState(),
	}, nil
}

func (c *Collector) Append(command AppendCommand) (EvidenceEvent, error) {
	c.mu.Lock()
	defer c.mu.Unlock()

	if c.finalized {
		return EvidenceEvent{}, errors.New("collector is finalized")
	}
	if command.payload == nil {
		return EvidenceEvent{}, errors.New("evidence payload is required")
	}

	eventType := command.payload.eventType()

	if eventType == EventRunFinalized {
		return EvidenceEvent{}, errors.New("RunFinalized can only be appended by Finalize")
	}
	if !c.started && eventType != EventRunStarted {
		return EvidenceEvent{}, errors.New("RunStarted must be the first evidence event")
	}
	if c.started && eventType == EventRunStarted {
		return EvidenceEvent{}, errors.New("RunStarted must be unique")
	}
	if c.started {
		runStarted, ok := c.events[0].payload.(RunStartedPayload)
		if !ok {
			return EvidenceEvent{}, errors.New("invalid RunStarted evidence payload")
		}
		if uint64(len(c.events)) >= runStarted.EffectiveConfig().Limits().MaxEvents() {
			return EvidenceEvent{}, errors.New("maximum evidence event count exceeded")
		}
	}

	if err := validateEventContext(eventType, command.context); err != nil {
		return EvidenceEvent{}, err
	}

	if eventType == EventScenarioPlanned || eventType == EventScenarioStarted || eventType == EventScenarioCompleted {
		scenarioID, ok := command.context.ScenarioID()
		if !ok {
			return EvidenceEvent{}, errors.New("scenario ID is required")
		}
		if err := c.state.validateScenarioEvent(eventType, scenarioID, command.payload); err != nil {
			return EvidenceEvent{}, err
		}
	}

	switch eventType {
	case EventObservationRecorded:
		targetID, _ := command.context.TargetID()
		if err := c.state.validateObservationEvent(targetID, command.payload); err != nil {
			return EvidenceEvent{}, err
		}
	case EventDeliveryStarted, EventDeliverySkipped,
		EventDeliveryCompleted, EventDeliveryInterrupted:
		if err := c.state.validateDeliveryEvent(eventType, command.context, command.payload); err != nil {
			return EvidenceEvent{}, err
		}
	case EventFaultInjectionRecorded:
		if err := c.state.validateFaultInjectionEvent(command.context, command.payload); err != nil {
			return EvidenceEvent{}, err
		}
	}

	clockTime := c.clock()
	if clockTime.IsZero() {
		return EvidenceEvent{}, errors.New("collector clock returned zero timestamp")
	}

	elapsed := clockTime.Sub(c.runOrigin)
	if elapsed < 0 {
		return EvidenceEvent{}, errors.New("collector clock precedes run origin")
	}
	recordedAt := clockTime.UTC()

	sequence := uint64(len(c.events) + 1)
	event, err := newEvidenceEvent(
		sequence,
		recordedAt,
		uint64(elapsed),
		command.context,
		command.payload,
	)
	if err != nil {
		return EvidenceEvent{}, err
	}

	c.events = append(c.events, event)
	if eventType == EventRunStarted {
		c.started = true
	}
	if eventType == EventScenarioPlanned || eventType == EventScenarioStarted || eventType == EventScenarioCompleted {
		scenarioID, _ := command.context.ScenarioID()
		c.state.applyScenarioEvent(eventType, scenarioID, command.payload)
	}
	switch eventType {
	case EventObservationRecorded:
		targetID, _ := command.context.TargetID()
		c.state.applyObservationEvent(targetID, command.payload)
	case EventDeliveryStarted, EventDeliverySkipped,
		EventDeliveryCompleted, EventDeliveryInterrupted:
		c.state.applyDeliveryEvent(eventType, command.context, command.payload)
	case EventFaultInjectionRecorded:
		c.state.applyFaultInjectionEvent(command.context)
	}

	return event, nil
}

func (c *Collector) Events() []EvidenceEvent {
	c.mu.Lock()
	defer c.mu.Unlock()

	events := make([]EvidenceEvent, len(c.events))
	copy(events, c.events)
	return events
}
