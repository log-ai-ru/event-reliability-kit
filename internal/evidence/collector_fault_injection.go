package evidence

import "errors"

func (s *collectorState) validateFaultInjectionEvent(
	context EnvelopeContext,
	payload EventPayload,
) error {
	scenarioID, hasScenario := context.ScenarioID()
	eventID, hasEvent := context.EventID()
	deliveryID, hasDelivery := context.DeliveryID()

	if !hasScenario || !hasEvent || !hasDelivery {
		return errors.New("fault injection identity is incomplete")
	}

	scenario, exists := s.scenarios[scenarioID]
	if !exists || !scenario.planned || !scenario.started || scenario.completed {
		return errors.New("scenario is not accepting fault injection evidence")
	}
	if scenario.plan.ScenarioType() != "ambiguous-ack" {
		return errors.New("fault injection evidence requires ambiguous-ack scenario")
	}

	delivery, exists := s.deliveries[deliveryID]
	if !exists ||
		delivery.scenarioID != scenarioID ||
		delivery.eventID != eventID ||
		!delivery.started ||
		delivery.terminal ||
		delivery.skipped {
		return errors.New("fault injection requires a matching active delivery")
	}

	if _, exists := s.faultInjections[deliveryID]; exists {
		return errors.New("fault injection evidence already recorded for delivery")
	}

	p, ok := payload.(FaultInjectionRecordedPayload)
	if !ok || !p.IsValid() {
		return errors.New("invalid fault injection payload")
	}

	return nil
}

func (s *collectorState) applyFaultInjectionEvent(context EnvelopeContext) {
	deliveryID, _ := context.DeliveryID()
	s.faultInjections[deliveryID] = struct{}{}
}
