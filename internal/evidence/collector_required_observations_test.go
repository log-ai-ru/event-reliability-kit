package evidence

import (
	"testing"

	"github.com/log-ai-ru/event-reliability-kit/internal/model"
)

func TestValidateRequiredObservations(t *testing.T) {
	tests := []struct {
		name      string
		recorded  map[model.TargetID][]model.ObservationPhase
		wantError bool
	}{
		{
			name:      "missing observations",
			recorded:  map[model.TargetID][]model.ObservationPhase{},
			wantError: true,
		},
		{
			name: "missing final observation",
			recorded: map[model.TargetID][]model.ObservationPhase{
				"target-1": {model.ObservationInitial},
			},
			wantError: true,
		},
		{
			name: "all required observations",
			recorded: map[model.TargetID][]model.ObservationPhase{
				"target-1": {model.ObservationInitial, model.ObservationFinal},
			},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			state := newCollectorState()

			scenarioID := model.ScenarioID("scenario-1")
			eventID := model.EventID("event-1")
			targetID := model.TargetID("target-1")

			event, err := NewPlannedLogicalEvent(eventID, 1, 1, model.NewJSONNull())
			if err != nil {
				t.Fatal(err)
			}
			step, err := NewPlannedStep(1, eventID, targetID, 1)
			if err != nil {
				t.Fatal(err)
			}
			constraints, err := NewScenarioConstraints(100, 1)
			if err != nil {
				t.Fatal(err)
			}
			plan, err := NewScenarioPlanEvidence(
				"duplicate",
				[]PlannedLogicalEvent{event},
				[]PlannedStep{step},
				nil,
				constraints,
			)
			if err != nil {
				t.Fatal(err)
			}
			state.scenarios[scenarioID] = &scenarioLifecycle{
				planned: true,
				plan:    plan,
			}

			for target, phases := range test.recorded {
				lifecycle := &observationLifecycle{}
				for _, phase := range phases {
					switch phase {
					case model.ObservationInitial:
						lifecycle.initial = true
					case model.ObservationFinal:
						lifecycle.final = true
					}
				}
				state.observations[target] = lifecycle
			}

			err = state.validateRequiredObservations()
			if (err != nil) != test.wantError {
				t.Fatalf("validateRequiredObservations() error = %v, wantError %v", err, test.wantError)
			}
		})
	}
}
