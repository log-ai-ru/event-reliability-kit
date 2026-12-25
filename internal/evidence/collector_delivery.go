package evidence

import (
	"errors"
)

func (s *collectorState) validateDeliveryEvent(
	eventType EventType,
	context EnvelopeContext,
	payload EventPayload,
) error {
	scenarioID, hasScenario := context.ScenarioID()
	eventID, hasEvent := context.EventID()
	deliveryID, hasDelivery := context.DeliveryID()

	if !hasScenario || !hasEvent || !hasDelivery {
		return errors.New("delivery identity is incomplete")
	}

	scenario, exists := s.scenarios[scenarioID]
	if !exists || !scenario.planned || !scenario.started || scenario.completed {
		return errors.New("scenario is not accepting deliveries")
	}

	switch eventType {
	case EventDeliveryStarted, EventDeliverySkipped:
		if _, exists := s.deliveries[deliveryID]; exists {
			return errors.New("delivery ID is already registered")
		}

		var attempt, step uint64

		switch p := payload.(type) {
		case DeliveryStartedPayload:
			if eventType != EventDeliveryStarted {
				return errors.New("invalid delivery payload type")
			}
			attempt = p.AttemptNumber()
			step = p.ScenarioStep()

		case DeliverySkippedPayload:
			if eventType != EventDeliverySkipped {
				return errors.New("invalid delivery payload type")
			}
			attempt = p.AttemptNumber()
			step = p.ScenarioStep()

		default:
			return errors.New("invalid delivery registration payload")
		}

		var plannedStep *PlannedStep
		for _, candidate := range scenario.plan.Steps() {
			if candidate.ScenarioStep() == step {
				copy := candidate
				plannedStep = &copy
				break
			}
		}

		if plannedStep == nil || plannedStep.EventID() != eventID {
			return errors.New("delivery does not match scenario plan")
		}
		for _, existing := range s.deliveries {
			if existing.scenarioID == scenarioID && existing.step == step {
				return errors.New("scenario step already has a registered delivery")
			}
		}

		if attempt == 0 {
			return errors.New("delivery attempt number must be positive")
		}

	case EventDeliveryCompleted, EventDeliveryInterrupted:
		delivery, exists := s.deliveries[deliveryID]
		if !exists {
			return errors.New("delivery must be registered before termination")
		}
		if delivery.scenarioID != scenarioID ||
			delivery.eventID != eventID {
			return errors.New("delivery identity mismatch")
		}
		if !delivery.started || delivery.terminal || delivery.skipped {
			return errors.New("delivery cannot transition to terminal state")
		}

		switch p := payload.(type) {
		case DeliveryCompletedPayload:
			if eventType != EventDeliveryCompleted {
				return errors.New("invalid delivery completion payload")
			}

		case DeliveryInterruptedPayload:
			if eventType != EventDeliveryInterrupted {
				return errors.New("invalid delivery interruption payload")
			}
			if p.AttemptNumber() != delivery.attempt {
				return errors.New("delivery attempt number mismatch")
			}

		default:
			return errors.New("invalid delivery terminal payload")
		}
	}

	return nil
}

func (s *collectorState) applyDeliveryEvent(
	eventType EventType,
	context EnvelopeContext,
	payload EventPayload,
) {
	scenarioID, _ := context.ScenarioID()
	eventID, _ := context.EventID()
	deliveryID, _ := context.DeliveryID()

	switch eventType {
	case EventDeliveryStarted:
		p := payload.(DeliveryStartedPayload)
		s.deliveries[deliveryID] = &deliveryLifecycle{
			scenarioID: scenarioID,
			eventID:    eventID,
			attempt:    p.AttemptNumber(),
			step:       p.ScenarioStep(),
			started:    true,
		}

	case EventDeliverySkipped:
		p := payload.(DeliverySkippedPayload)
		s.deliveries[deliveryID] = &deliveryLifecycle{
			scenarioID: scenarioID,
			eventID:    eventID,
			attempt:    p.AttemptNumber(),
			step:       p.ScenarioStep(),
			terminal:   true,
			skipped:    true,
		}

	case EventDeliveryCompleted, EventDeliveryInterrupted:
		delivery := s.deliveries[deliveryID]
		delivery.terminal = true
		delivery.terminalType = eventType

		var start, end uint64
		var hasStart, hasEnd bool

		switch p := payload.(type) {
		case DeliveryCompletedPayload:
			start, hasStart = p.AdapterElapsedStartNS()
			end, hasEnd = p.AdapterElapsedEndNS()
		case DeliveryInterruptedPayload:
			start, hasStart = p.AdapterElapsedStartNS()
			end, hasEnd = p.AdapterElapsedEndNS()
		}

		if hasStart && hasEnd {
			delivery.adapterElapsedStart = start
			delivery.adapterElapsedEnd = end
			delivery.hasAdapterInterval = true
		}
	}
}
