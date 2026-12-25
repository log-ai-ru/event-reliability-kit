package scenarios

import (
	"errors"
	"fmt"
	"time"

	"github.com/log-ai-ru/event-reliability-kit/internal/evidence"
	"github.com/log-ai-ru/event-reliability-kit/internal/model"
)

type ConcurrentPlanner struct{}

func (ConcurrentPlanner) BuildPlan(input ScenarioInput) (ScenarioPlan, error) {
	if input.ScenarioType() != "concurrent" {
		return ScenarioPlan{}, errors.New("concurrent planner received another scenario type")
	}

	events := input.Events()
	targets := input.TargetIDs()

	if len(events) < 2 {
		return ScenarioPlan{}, errors.New("concurrent scenario requires at least two logical events")
	}

	if len(targets) != 1 {
		return ScenarioPlan{}, errors.New("concurrent scenario requires exactly one target")
	}

	if uint64(len(events)) > input.Constraints().MaxDeliveries() {
		return ScenarioPlan{}, errors.New("logical events exceed maximum deliveries")
	}

	parameters := input.EffectiveParameters()

	attemptsValue, ok := parameters.Lookup("min_overlap_attempts")
	if !ok {
		return ScenarioPlan{}, errors.New("min_overlap_attempts parameter is required")
	}

	attemptsNumber, ok := attemptsValue.NumberString()
	if !ok {
		return ScenarioPlan{}, errors.New("min_overlap_attempts must be an integer")
	}

	minAttempts, err := parsePositiveInteger(attemptsNumber)
	if err != nil {
		return ScenarioPlan{}, fmt.Errorf("invalid min_overlap_attempts: %w", err)
	}

	if minAttempts < 2 || minAttempts > uint64(len(events)) {
		return ScenarioPlan{}, errors.New("min_overlap_attempts must be between 2 and the group size")
	}

	durationValue, ok := parameters.Lookup("min_overlap_duration")
	if !ok {
		return ScenarioPlan{}, errors.New("min_overlap_duration parameter is required")
	}

	durationString, ok := durationValue.StringValue()
	if !ok {
		return ScenarioPlan{}, errors.New("min_overlap_duration must be a duration string")
	}

	duration, err := time.ParseDuration(durationString)
	if err != nil || duration <= 0 {
		return ScenarioPlan{}, errors.New("min_overlap_duration must be a positive duration")
	}

	if uint64(duration) > input.Constraints().MaxDurationNS() {
		return ScenarioPlan{}, errors.New("min_overlap_duration exceeds scenario maximum duration")
	}

	plannedEvents := make([]evidence.PlannedLogicalEvent, 0, len(events))
	steps := make([]evidence.PlannedStep, 0, len(events))
	scenarioSteps := make([]uint64, 0, len(events))

	seen := make(map[model.EventID]struct{}, len(events))

	for i, event := range events {
		if _, exists := seen[event.ID()]; exists {
			return ScenarioPlan{}, errors.New("duplicate logical event identifier")
		}
		seen[event.ID()] = struct{}{}

		stepNumber := uint64(i + 1)

		planned, err := evidence.NewPlannedLogicalEvent(
			event.ID(),
			event.Version(),
			stepNumber,
			event.Payload(),
		)
		if err != nil {
			return ScenarioPlan{}, err
		}
		plannedEvents = append(plannedEvents, planned)

		step, err := evidence.NewPlannedStep(
			stepNumber,
			event.ID(),
			targets[0],
			stepNumber,
		)
		if err != nil {
			return ScenarioPlan{}, err
		}
		steps = append(steps, step)
		scenarioSteps = append(scenarioSteps, stepNumber)
	}

	workerCount := uint64(len(steps))

	barrier, err := evidence.NewBarrierPlan(workerCount, true)
	if err != nil {
		return ScenarioPlan{}, err
	}

	group, err := evidence.NewConcurrencyGroup(
		"concurrent-1",
		scenarioSteps,
		workerCount,
		barrier,
		minAttempts,
		uint64(duration),
	)
	if err != nil {
		return ScenarioPlan{}, err
	}

	plan, err := evidence.NewScenarioPlanEvidence(
		"concurrent",
		plannedEvents,
		steps,
		[]evidence.ConcurrencyGroup{group},
		input.Constraints(),
	)
	if err != nil {
		return ScenarioPlan{}, err
	}

	return NewScenarioPlan(parameters, plan)
}

func parsePositiveInteger(value string) (uint64, error) {
	if value == "" {
		return 0, errors.New("empty integer")
	}

	var result uint64
	for _, digit := range value {
		if digit < '0' || digit > '9' {
			return 0, errors.New("expected an unsigned decimal integer")
		}

		if result > (^uint64(0)-uint64(digit-'0'))/10 {
			return 0, errors.New("integer overflow")
		}

		result = result*10 + uint64(digit-'0')
	}

	if result == 0 {
		return 0, errors.New("integer must be positive")
	}

	return result, nil
}

var _ ScenarioPlanner = ConcurrentPlanner{}
