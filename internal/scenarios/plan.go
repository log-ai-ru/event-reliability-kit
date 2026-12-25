package scenarios

import (
	"errors"

	"github.com/log-ai-ru/event-reliability-kit/internal/evidence"
	"github.com/log-ai-ru/event-reliability-kit/internal/model"
)

type ScenarioPlan struct {
	effectiveParameters model.JSONValue
	evidencePlan        evidence.ScenarioPlanEvidence
}

func NewScenarioPlan(
	effectiveParameters model.JSONValue,
	evidencePlan evidence.ScenarioPlanEvidence,
) (ScenarioPlan, error) {
	if !effectiveParameters.IsValid() {
		return ScenarioPlan{}, errors.New("effective scenario parameters are invalid")
	}
	if !validScenarioType(evidencePlan.ScenarioType()) {
		return ScenarioPlan{}, errors.New("scenario plan type is invalid")
	}

	return ScenarioPlan{
		effectiveParameters: effectiveParameters,
		evidencePlan:        evidencePlan,
	}, nil
}

func (p ScenarioPlan) EffectiveParameters() model.JSONValue {
	return p.effectiveParameters
}

func (p ScenarioPlan) EvidencePlan() evidence.ScenarioPlanEvidence {
	return p.evidencePlan
}

type ScenarioPlanner interface {
	BuildPlan(input ScenarioInput) (ScenarioPlan, error)
}

func validScenarioType(value string) bool {
	switch value {
	case "duplicate", "out-of-order", "ambiguous-ack", "concurrent":
		return true
	default:
		return false
	}
}
