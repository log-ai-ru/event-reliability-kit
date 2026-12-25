package evidence

import (
	"errors"

	"github.com/log-ai-ru/event-reliability-kit/internal/model"
)

type scenarioLifecycle struct {
	planned   bool
	started   bool
	completed bool
	plan      ScenarioPlanEvidence
}

type deliveryLifecycle struct {
	scenarioID   model.ScenarioID
	eventID      model.EventID
	attempt      uint64
	step         uint64
	started      bool
	terminal     bool
	terminalType EventType
	skipped      bool

	adapterElapsedStart uint64
	adapterElapsedEnd   uint64
	hasAdapterInterval  bool
}

type observationLifecycle struct {
	initial bool
	final   bool
}

type collectorState struct {
	scenarios       map[model.ScenarioID]*scenarioLifecycle
	deliveries      map[model.DeliveryID]*deliveryLifecycle
	observations    map[model.TargetID]*observationLifecycle
	faultInjections map[model.DeliveryID]struct{}
}

func newCollectorState() collectorState {
	return collectorState{
		scenarios:       make(map[model.ScenarioID]*scenarioLifecycle),
		deliveries:      make(map[model.DeliveryID]*deliveryLifecycle),
		observations:    make(map[model.TargetID]*observationLifecycle),
		faultInjections: make(map[model.DeliveryID]struct{}),
	}
}

func (s *collectorState) validateRequiredObservations() error {
	requiredTargets := make(map[model.TargetID]struct{})

	for _, scenario := range s.scenarios {
		for _, step := range scenario.plan.Steps() {
			requiredTargets[step.TargetID()] = struct{}{}
		}
	}

	for targetID := range requiredTargets {
		observation := s.observations[targetID]
		if observation == nil {
			return errors.New("required target observations are missing")
		}
		if !observation.initial || !observation.final {
			return errors.New("required initial and final observations must be recorded")
		}
	}

	return nil
}

func (s *collectorState) validateFinalState() error {
	for _, scenario := range s.scenarios {
		if !scenario.planned || !scenario.completed {
			return errors.New("all planned scenarios must be completed")
		}
	}

	for _, delivery := range s.deliveries {
		if !delivery.terminal {
			return errors.New("all registered deliveries must be terminal")
		}
	}

	if err := s.validateRequiredObservations(); err != nil {
		return err
	}

	return nil
}
