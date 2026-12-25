package evidence

import (
	"errors"

	"github.com/log-ai-ru/event-reliability-kit/internal/model"
)

type ScenarioPlannedPayload struct {
	effectiveParameters model.JSONValue
	plan                ScenarioPlanEvidence
}

func NewScenarioPlannedPayload(
	effectiveParameters model.JSONValue,
	plan ScenarioPlanEvidence,
) (ScenarioPlannedPayload, error) {
	if !effectiveParameters.IsValid() {
		return ScenarioPlannedPayload{}, errors.New("effective parameters must be valid JSON")
	}
	if !validScenarioType(plan.scenarioType) ||
		len(plan.events) == 0 ||
		len(plan.steps) == 0 ||
		plan.constraints.maxDurationNS == 0 ||
		plan.constraints.maxDeliveries == 0 {
		return ScenarioPlannedPayload{}, errors.New("invalid scenario plan evidence")
	}

	validatedPlan, err := NewScenarioPlanEvidence(
		plan.scenarioType,
		plan.Events(),
		plan.Steps(),
		plan.ConcurrencyGroups(),
		plan.constraints,
	)
	if err != nil {
		return ScenarioPlannedPayload{}, err
	}

	return ScenarioPlannedPayload{
		effectiveParameters: effectiveParameters,
		plan:                validatedPlan,
	}, nil
}

func (p ScenarioPlannedPayload) EffectiveParameters() model.JSONValue {
	return p.effectiveParameters
}

func (p ScenarioPlannedPayload) Plan() ScenarioPlanEvidence {
	return p.plan
}

func (p ScenarioPlannedPayload) eventType() EventType {
	return EventScenarioPlanned
}

type ScenarioStartedPayload struct{}

func NewScenarioStartedPayload() ScenarioStartedPayload {
	return ScenarioStartedPayload{}
}

func (ScenarioStartedPayload) eventType() EventType {
	return EventScenarioStarted
}
