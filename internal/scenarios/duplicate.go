package scenarios

import (
	"errors"

	"github.com/log-ai-ru/event-reliability-kit/internal/evidence"
	"github.com/log-ai-ru/event-reliability-kit/internal/model"
)

type DuplicatePlanner struct{}

func (DuplicatePlanner) BuildPlan(input ScenarioInput) (ScenarioPlan, error) {
	if input.ScenarioType() != "duplicate" {
		return ScenarioPlan{}, errors.New("duplicate planner received another scenario type")
	}

	events := input.Events()
	targets := input.TargetIDs()

	if len(events) != 1 {
		return ScenarioPlan{}, errors.New("duplicate scenario requires exactly one logical event")
	}
	if len(targets) != 1 {
		return ScenarioPlan{}, errors.New("duplicate scenario requires exactly one target")
	}

	repetitions, ok := input.EffectiveParameters().Lookup("repetitions")
	if !ok {
		return ScenarioPlan{}, errors.New("duplicate repetitions parameter is required")
	}

	token, ok := repetitions.NumberString()
	if !ok {
		return ScenarioPlan{}, errors.New("duplicate repetitions must be an integer")
	}

	count, err := parsePositiveUint(token)
	if err != nil {
		return ScenarioPlan{}, errors.New("invalid duplicate repetitions")
	}

	constraints := input.Constraints()
	if count > constraints.MaxDeliveries() {
		return ScenarioPlan{}, errors.New("duplicate repetitions exceed maximum deliveries")
	}

	event, err := evidence.NewPlannedLogicalEvent(
		events[0].ID(),
		events[0].Version(),
		1,
		events[0].Payload(),
	)
	if err != nil {
		return ScenarioPlan{}, err
	}

	steps := make([]evidence.PlannedStep, 0, count)
	for i := uint64(1); i <= count; i++ {
		step, err := evidence.NewPlannedStep(
			i,
			events[0].ID(),
			targets[0],
			i,
		)
		if err != nil {
			return ScenarioPlan{}, err
		}
		steps = append(steps, step)
	}

	plan, err := evidence.NewScenarioPlanEvidence(
		"duplicate",
		[]evidence.PlannedLogicalEvent{event},
		steps,
		nil,
		constraints,
	)
	if err != nil {
		return ScenarioPlan{}, err
	}

	return NewScenarioPlan(input.EffectiveParameters(), plan)
}

func parsePositiveUint(token string) (uint64, error) {
	if token == "" {
		return 0, errors.New("empty integer")
	}

	var value uint64
	for _, digit := range token {
		if digit < '0' || digit > '9' {
			return 0, errors.New("not an unsigned integer")
		}

		n := uint64(digit - '0')
		if value > (^uint64(0)-n)/10 {
			return 0, errors.New("integer overflow")
		}
		value = value*10 + n
	}

	if value == 0 {
		return 0, errors.New("integer must be positive")
	}

	return value, nil
}

var _ ScenarioPlanner = DuplicatePlanner{}
var _ = model.EventID("")
