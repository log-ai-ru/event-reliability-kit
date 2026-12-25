package scenarios

import (
	"errors"

	"github.com/log-ai-ru/event-reliability-kit/internal/evidence"
	"github.com/log-ai-ru/event-reliability-kit/internal/model"
)

type ScenarioInput struct {
	scenarioType        string
	events              []model.LogicalEvent
	targetIDs           []model.TargetID
	effectiveParameters model.JSONValue
	constraints         evidence.ScenarioConstraints
}

func NewScenarioInput(
	scenarioType string,
	events []model.LogicalEvent,
	targetIDs []model.TargetID,
	effectiveParameters model.JSONValue,
	constraints evidence.ScenarioConstraints,
) (ScenarioInput, error) {
	if !validScenarioType(scenarioType) {
		return ScenarioInput{}, errors.New("unsupported scenario type")
	}
	if len(events) == 0 || len(targetIDs) == 0 {
		return ScenarioInput{}, errors.New("scenario input requires events and targets")
	}
	if !effectiveParameters.IsValid() {
		return ScenarioInput{}, errors.New("effective scenario parameters are invalid")
	}
	if constraints.MaxDurationNS() == 0 || constraints.MaxDeliveries() == 0 {
		return ScenarioInput{}, errors.New("invalid scenario constraints")
	}

	eventIDs := make(map[model.EventID]struct{}, len(events))
	for _, event := range events {
		if event.ID() == "" || event.Version() == 0 || !event.Payload().IsValid() {
			return ScenarioInput{}, errors.New("scenario input contains an invalid event")
		}
		if _, exists := eventIDs[event.ID()]; exists {
			return ScenarioInput{}, errors.New("scenario input contains duplicate event IDs")
		}
		eventIDs[event.ID()] = struct{}{}
	}

	targetSet := make(map[model.TargetID]struct{}, len(targetIDs))
	for _, targetID := range targetIDs {
		if targetID == "" {
			return ScenarioInput{}, errors.New("scenario input contains an empty target ID")
		}
		if _, exists := targetSet[targetID]; exists {
			return ScenarioInput{}, errors.New("scenario input contains duplicate target IDs")
		}
		targetSet[targetID] = struct{}{}
	}

	return ScenarioInput{
		scenarioType:        scenarioType,
		events:              append([]model.LogicalEvent(nil), events...),
		targetIDs:           append([]model.TargetID(nil), targetIDs...),
		effectiveParameters: effectiveParameters,
		constraints:         constraints,
	}, nil
}

func (i ScenarioInput) ScenarioType() string {
	return i.scenarioType
}

func (i ScenarioInput) Events() []model.LogicalEvent {
	return append([]model.LogicalEvent(nil), i.events...)
}

func (i ScenarioInput) TargetIDs() []model.TargetID {
	return append([]model.TargetID(nil), i.targetIDs...)
}

func (i ScenarioInput) EffectiveParameters() model.JSONValue {
	return i.effectiveParameters
}

func (i ScenarioInput) Constraints() evidence.ScenarioConstraints {
	return i.constraints
}
