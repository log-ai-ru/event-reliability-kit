package main

import (
	"fmt"

	"github.com/log-ai-ru/event-reliability-kit/internal/config"
	"github.com/log-ai-ru/event-reliability-kit/internal/evidence"
	"github.com/log-ai-ru/event-reliability-kit/internal/model"
	"github.com/log-ai-ru/event-reliability-kit/internal/runner"
	"github.com/log-ai-ru/event-reliability-kit/internal/scenarios"
)

func buildScenarioJobs(suite config.Suite) ([]runner.ScenarioJob, error) {
	events := make(map[model.EventID]model.LogicalEvent, len(suite.Events))

	for _, item := range suite.Events {
		event, err := model.NewLogicalEvent(item.ID, item.Version, item.Payload)
		if err != nil {
			return nil, fmt.Errorf("event %q: %w", item.ID, err)
		}
		events[item.ID] = event
	}

	jobs := make([]runner.ScenarioJob, 0, len(suite.Scenarios))

	for _, item := range suite.Scenarios {
		selectedEvents := make([]model.LogicalEvent, 0, len(item.Events))

		for _, eventID := range item.Events {
			event, exists := events[eventID]
			if !exists {
				return nil, fmt.Errorf("scenario %q references unknown event %q", item.ID, eventID)
			}
			selectedEvents = append(selectedEvents, event)
		}

		constraints, err := evidence.NewScenarioConstraints(
			item.Constraints.MaxDurationNS,
			item.Constraints.MaxDeliveries,
		)
		if err != nil {
			return nil, fmt.Errorf("scenario %q constraints: %w", item.ID, err)
		}

		input, err := scenarios.NewScenarioInput(
			item.Type,
			selectedEvents,
			item.Targets,
			item.Parameters,
			constraints,
		)
		if err != nil {
			return nil, fmt.Errorf("scenario %q input: %w", item.ID, err)
		}

		var planner scenarios.ScenarioPlanner

		switch item.Type {
		case "duplicate":
			planner = scenarios.DuplicatePlanner{}
		case "out-of-order":
			planner = scenarios.OutOfOrderPlanner{}
		case "ambiguous-ack":
			planner = scenarios.AmbiguousAckPlanner{}
		case "concurrent":
			planner = scenarios.ConcurrentPlanner{}
		default:
			return nil, fmt.Errorf("unsupported scenario type %q", item.Type)
		}

		jobs = append(jobs, runner.ScenarioJob{
			ID:      item.ID,
			Input:   input,
			Planner: planner,
		})
	}

	return jobs, nil
}
