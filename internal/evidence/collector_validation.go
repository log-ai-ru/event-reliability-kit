package evidence

import "errors"

func validateEventContext(eventType EventType, context EnvelopeContext) error {
	scenarioID, hasScenario := context.ScenarioID()
	eventID, hasEvent := context.EventID()
	deliveryID, hasDelivery := context.DeliveryID()
	_, hasTarget := context.TargetID()

	switch eventType {
	case EventRunStarted:
		if hasScenario || hasEvent || hasDelivery || hasTarget {
			return errors.New("RunStarted must not contain entity identifiers")
		}

	case EventScenarioPlanned, EventScenarioStarted, EventScenarioCompleted:
		if !hasScenario || hasEvent || hasDelivery || hasTarget {
			return errors.New("scenario event requires only scenario ID")
		}

	case EventDeliverySkipped, EventDeliveryStarted,
		EventDeliveryCompleted, EventDeliveryInterrupted:
		if !hasScenario || !hasEvent || !hasDelivery || hasTarget {
			return errors.New("delivery event requires scenario, event, and delivery IDs")
		}
	case EventFaultInjectionRecorded:
		if !hasScenario || !hasEvent || !hasDelivery || hasTarget {
			return errors.New("fault injection event requires scenario, event, and delivery IDs")
		}

	case EventObservationRecorded:
		if !hasTarget || hasEvent || hasDelivery {
			return errors.New("observation event requires target ID and must not contain event or delivery ID")
		}
		if hasScenario && scenarioID == "" {
			return errors.New("observation scenario ID must not be empty")
		}

	case EventInvariantEvaluated:
		if hasEvent || hasDelivery {
			return errors.New("invariant event must not contain delivery or event ID")
		}

	default:
		return errors.New("unsupported evidence event type")
	}

	if hasScenario && scenarioID == "" {
		return errors.New("scenario ID must not be empty")
	}
	if hasEvent && eventID == "" {
		return errors.New("event ID must not be empty")
	}
	if hasDelivery && deliveryID == "" {
		return errors.New("delivery ID must not be empty")
	}

	return nil
}
