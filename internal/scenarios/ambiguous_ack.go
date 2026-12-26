package scenarios

import (
	"errors"

	"github.com/log-ai-ru/event-reliability-kit/internal/evidence"
)

type AmbiguousAckPlanner struct{}

func (AmbiguousAckPlanner) BuildPlan(input ScenarioInput) (ScenarioPlan, error) {
	if input.ScenarioType() != "ambiguous-ack" {
		return ScenarioPlan{}, errors.New("ambiguous-ack planner received another scenario type")
	}

	events := input.Events()
	targets := input.TargetIDs()
	constraints := input.Constraints()

	if len(events) != 1 {
		return ScenarioPlan{}, errors.New("ambiguous-ack scenario requires exactly one logical event")
	}

	if len(targets) != 1 {
		return ScenarioPlan{}, errors.New("ambiguous-ack scenario requires exactly one target")
	}

	if constraints.MaxDeliveries() < 2 {
		return ScenarioPlan{}, errors.New("ambiguous-ack scenario requires at least two allowed deliveries")
	}

	plannedEvent, err := evidence.NewPlannedLogicalEvent(
		events[0].ID(),
		events[0].Version(),
		1,
		events[0].Payload(),
	)
	if err != nil {
		return ScenarioPlan{}, err
	}

	steps := make([]evidence.PlannedStep, 0, 2)
	for i := uint64(1); i <= 2; i++ {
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
		"ambiguous-ack",
		[]evidence.PlannedLogicalEvent{plannedEvent},
		steps,
		nil,
		constraints,
	)
	if err != nil {
		return ScenarioPlan{}, err
	}

	return NewScenarioPlan(input.EffectiveParameters(), plan)
}

var _ ScenarioPlanner = AmbiguousAckPlanner{}
