package evidence

import (
	"errors"

	"github.com/log-ai-ru/event-reliability-kit/internal/model"
)

func (s *collectorState) validateScenarioEvent(
	eventType EventType,
	scenarioID model.ScenarioID,
	payload EventPayload,
) error {
	switch eventType {
	case EventScenarioPlanned:
		if _, exists := s.scenarios[scenarioID]; exists {
			return errors.New("scenario is already registered")
		}
		if _, ok := payload.(ScenarioPlannedPayload); !ok {
			return errors.New("invalid ScenarioPlanned payload")
		}

	case EventScenarioStarted:
		scenario, exists := s.scenarios[scenarioID]
		if !exists || !scenario.planned {
			return errors.New("scenario must be planned before start")
		}
		if scenario.started || scenario.completed {
			return errors.New("scenario cannot be started in its current state")
		}
		if _, ok := payload.(ScenarioStartedPayload); !ok {
			return errors.New("invalid ScenarioStarted payload")
		}

	case EventScenarioCompleted:
		scenario, exists := s.scenarios[scenarioID]
		if !exists || !scenario.planned {
			return errors.New("scenario must be planned before completion")
		}
		if scenario.completed {
			return errors.New("scenario is already completed")
		}
		completed, ok := payload.(ScenarioCompletedPayload)
		if !ok {
			return errors.New("invalid ScenarioCompleted payload")
		}
		if err := s.validateScenarioCompletion(scenarioID, scenario, completed); err != nil {
			return err
		}
	}
	return nil
}

func (s *collectorState) applyScenarioEvent(
	eventType EventType,
	scenarioID model.ScenarioID,
	payload EventPayload,
) {
	switch eventType {
	case EventScenarioPlanned:
		planned := payload.(ScenarioPlannedPayload)
		s.scenarios[scenarioID] = &scenarioLifecycle{
			planned: true,
			plan:    planned.Plan(),
		}
	case EventScenarioStarted:
		s.scenarios[scenarioID].started = true
	case EventScenarioCompleted:
		s.scenarios[scenarioID].completed = true
	}
}

func (s *collectorState) validateScenarioCompletion(
	scenarioID model.ScenarioID,
	scenario *scenarioLifecycle,
	payload ScenarioCompletedPayload,
) error {
	planned := uint64(len(scenario.plan.Steps()))
	var materialized, started, completed, interrupted, skipped uint64

	for _, delivery := range s.deliveries {
		if delivery.scenarioID != scenarioID {
			continue
		}
		materialized++
		if delivery.skipped {
			skipped++
			continue
		}
		if delivery.started {
			started++
		}
		if !delivery.terminal {
			return errors.New("scenario has unfinished deliveries")
		}
		switch delivery.terminalType {
		case EventDeliveryCompleted:
			completed++
		case EventDeliveryInterrupted:
			interrupted++
		default:
			return errors.New("scenario delivery has invalid terminal state")
		}
	}

	if materialized > planned {
		return errors.New("materialized deliveries exceed planned steps")
	}

	unmaterialized := planned - materialized
	if payload.PlannedAttempts() != planned ||
		payload.MaterializedAttempts() != materialized ||
		payload.StartedAttempts() != started ||
		payload.CompletedAttempts() != completed ||
		payload.InterruptedAttempts() != interrupted ||
		payload.SkippedAttempts() != skipped ||
		payload.UnmaterializedAttempts() != unmaterialized {
		return errors.New("scenario delivery counters do not match collector state")
	}

	if !scenario.started {
		if payload.Status() != model.ScenarioSkipped || materialized != 0 {
			return errors.New("scenario not started must be skipped without deliveries")
		}
	} else if payload.Status() == model.ScenarioSkipped {
		return errors.New("started scenario cannot be skipped")
	}
	if !scenario.started {
		if len(payload.OverlapMeasurements()) != 0 {
			return errors.New("skipped scenario cannot contain overlap measurements")
		}
	} else {
		groups := scenario.plan.ConcurrencyGroups()
		measurements := payload.OverlapMeasurements()

		if len(measurements) != len(groups) {
			return errors.New("overlap measurements do not match concurrency groups")
		}

		measurementByGroup := make(map[string]OverlapMeasurement, len(measurements))
		for _, measurement := range measurements {
			measurementByGroup[measurement.GroupID()] = measurement
		}

		for _, group := range groups {
			intervals := make([]overlapInterval, 0, len(group.ScenarioSteps()))

			for _, scenarioStep := range group.ScenarioSteps() {
				var found *deliveryLifecycle

				for _, delivery := range s.deliveries {
					if delivery.scenarioID == scenarioID && delivery.step == scenarioStep {
						found = delivery
						break
					}
				}

				if found == nil || !found.started || !found.terminal ||
					(found.terminalType != EventDeliveryCompleted &&
						found.terminalType != EventDeliveryInterrupted) {
					return errors.New("concurrency group contains an uncompleted delivery step")
				}

				if found.hasAdapterInterval {
					intervals = append(intervals, overlapInterval{
						start: found.adapterElapsedStart,
						end:   found.adapterElapsedEnd,
					})
				}
			}

			measurement, exists := measurementByGroup[group.GroupID()]
			if !exists {
				return errors.New("concurrency group measurement is missing")
			}

			calculated, err := calculateOverlap(intervals, group.MinOverlapAttempts())
			if err != nil {
				return err
			}

			if measurement.MaxSimultaneousAttempts() != calculated.maxSimultaneous ||
				measurement.QualifyingDurationNS() != calculated.qualifyingNS {
				return errors.New("overlap measurement does not match delivery intervals")
			}

			if calculated.maxSimultaneous > group.WorkerCount() {
				return errors.New("measured concurrency exceeds configured worker count")
			}

			if calculated.validIntervals < group.MinOverlapAttempts() ||
				calculated.maxSimultaneous < group.MinOverlapAttempts() ||
				calculated.qualifyingNS < group.MinOverlapDurationNS() {
				if payload.Status() != model.ScenarioError {
					return errors.New("insufficient concurrency overlap requires ERROR status")
				}
			}
		}
	}
	return nil
}
