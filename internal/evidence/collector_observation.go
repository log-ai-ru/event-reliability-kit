package evidence

import (
	"errors"

	"github.com/log-ai-ru/event-reliability-kit/internal/model"
)

func (s *collectorState) validateObservationEvent(
	targetID model.TargetID,
	payload EventPayload,
) error {
	observation, ok := payload.(ObservationRecordedPayload)
	if !ok {
		return errors.New("invalid ObservationRecorded payload")
	}

	lifecycle := s.observations[targetID]
	if lifecycle == nil {
		return nil
	}

	switch observation.Phase() {
	case model.ObservationInitial:
		if lifecycle.initial {
			return errors.New("initial observation already recorded for target")
		}
	case model.ObservationFinal:
		if lifecycle.final {
			return errors.New("final observation already recorded for target")
		}
	default:
		return errors.New("invalid observation phase")
	}

	return nil
}

func (s *collectorState) applyObservationEvent(
	targetID model.TargetID,
	payload EventPayload,
) {
	observation := payload.(ObservationRecordedPayload)

	lifecycle := s.observations[targetID]
	if lifecycle == nil {
		lifecycle = &observationLifecycle{}
		s.observations[targetID] = lifecycle
	}

	switch observation.Phase() {
	case model.ObservationInitial:
		lifecycle.initial = true
	case model.ObservationFinal:
		lifecycle.final = true
	}
}
