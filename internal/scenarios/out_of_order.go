package scenarios

import (
	"errors"
	"fmt"

	"github.com/log-ai-ru/event-reliability-kit/internal/evidence"
	"github.com/log-ai-ru/event-reliability-kit/internal/model"
)

type OutOfOrderPlanner struct{}

func (OutOfOrderPlanner) BuildPlan(input ScenarioInput) (ScenarioPlan, error) {
	if input.ScenarioType() != "out-of-order" {
		return ScenarioPlan{}, errors.New("out-of-order planner received another scenario type")
	}

	events := input.Events()
	targets := input.TargetIDs()

	if len(events) < 2 {
		return ScenarioPlan{}, errors.New("out-of-order scenario requires at least two logical events")
	}
	if len(targets) != 1 {
		return ScenarioPlan{}, errors.New("out-of-order scenario requires exactly one target")
	}

	if uint64(len(events)) > input.Constraints().MaxDeliveries() {
		return ScenarioPlan{}, errors.New("logical events exceed maximum deliveries")
	}

	value, ok := input.EffectiveParameters().Lookup("delivery_order")
	if !ok {
		return ScenarioPlan{}, errors.New("delivery_order parameter is required")
	}

	orderValues := value.Elements()
	if value.Kind() != model.JSONKindArray || len(orderValues) != len(events) {
		return ScenarioPlan{}, errors.New("delivery_order must contain every logical event exactly once")
	}

	eventsByID := make(map[model.EventID]model.LogicalEvent, len(events))
	plannedEvents := make([]evidence.PlannedLogicalEvent, 0, len(events))

	for i, event := range events {
		if _, exists := eventsByID[event.ID()]; exists {
			return ScenarioPlan{}, errors.New("duplicate logical event identifier")
		}
		eventsByID[event.ID()] = event

		planned, err := evidence.NewPlannedLogicalEvent(
			event.ID(),
			event.Version(),
			uint64(i+1),
			event.Payload(),
		)
		if err != nil {
			return ScenarioPlan{}, err
		}
		plannedEvents = append(plannedEvents, planned)
	}

	steps := make([]evidence.PlannedStep, 0, len(events))
	seen := make(map[model.EventID]struct{}, len(events))
	outOfOrder := false

	for i, orderValue := range orderValues {
		eventIDString, ok := orderValue.StringValue()
		if !ok || eventIDString == "" {
			return ScenarioPlan{}, fmt.Errorf("delivery_order item %d must be a non-empty string", i)
		}

		eventID := model.EventID(eventIDString)
		if _, exists := eventsByID[eventID]; !exists {
			return ScenarioPlan{}, fmt.Errorf("delivery_order references unknown event %q", eventID)
		}
		if _, exists := seen[eventID]; exists {
			return ScenarioPlan{}, fmt.Errorf("delivery_order contains duplicate event %q", eventID)
		}
		seen[eventID] = struct{}{}

		logicalPosition := uint64(0)
		for j, event := range events {
			if event.ID() == eventID {
				logicalPosition = uint64(j + 1)
				break
			}
		}
		if logicalPosition != uint64(i+1) {
			outOfOrder = true
		}

		step, err := evidence.NewPlannedStep(
			uint64(i+1),
			eventID,
			targets[0],
			uint64(i+1),
		)
		if err != nil {
			return ScenarioPlan{}, err
		}
		steps = append(steps, step)
	}

	if !outOfOrder {
		return ScenarioPlan{}, errors.New("delivery_order does not differ from logical event order")
	}

	plan, err := evidence.NewScenarioPlanEvidence(
		"out-of-order",
		plannedEvents,
		steps,
		nil,
		input.Constraints(),
	)
	if err != nil {
		return ScenarioPlan{}, err
	}

	return NewScenarioPlan(input.EffectiveParameters(), plan)
}

var _ ScenarioPlanner = OutOfOrderPlanner{}
