package config

import (
	"errors"

	"github.com/log-ai-ru/event-reliability-kit/internal/model"
)

func decodeInvariants(value any, targets []SuiteTarget) ([]SuiteInvariant, error) {
	array, err := requireArray(value, "invariants")
	if err != nil {
		return nil, err
	}

	knownTargets := make(map[model.TargetID]struct{}, len(targets))
	for _, target := range targets {
		knownTargets[target.ID] = struct{}{}
	}

	result := make([]SuiteInvariant, 0, len(array))
	seen := make(map[model.InvariantID]struct{}, len(array))

	for i, raw := range array {
		path := indexedPath("invariants", i)
		object, err := requireObject(raw, path)
		if err != nil {
			return nil, err
		}
		if err := rejectUnknownFields(object, path,
			"id", "target", "phase", "path", "operator", "expected"); err != nil {
			return nil, err
		}
		if err := requireFields(object, path,
			"id", "target", "phase", "path", "operator"); err != nil {
			return nil, err
		}

		idText, err := requireString(object["id"], path+".id")
		if err != nil {
			return nil, err
		}
		targetText, err := requireString(object["target"], path+".target")
		if err != nil {
			return nil, err
		}
		phaseText, err := requireString(object["phase"], path+".phase")
		if err != nil {
			return nil, err
		}
		pointer, err := requireString(object["path"], path+".path")
		if err != nil {
			return nil, err
		}
		operatorText, err := requireString(object["operator"], path+".operator")
		if err != nil {
			return nil, err
		}

		id := model.InvariantID(idText)
		if idText == "" {
			return nil, invalid(path+".id", errors.New("invariant ID must not be empty"))
		}
		if _, exists := seen[id]; exists {
			return nil, invalid(path+".id", errors.New("duplicate invariant ID"))
		}
		seen[id] = struct{}{}

		targetID := model.TargetID(targetText)
		if _, exists := knownTargets[targetID]; !exists {
			return nil, invalid(path+".target", errors.New("unknown target ID"))
		}

		phase := model.ObservationPhase(phaseText)
		operator := model.InvariantOperator(operatorText)

		var expected *model.JSONValue
		if rawExpected, exists := object["expected"]; exists {
			value, err := toModelJSONValue(rawExpected)
			if err != nil {
				return nil, invalid(path+".expected", err)
			}
			expected = &value
		}

		if _, err := model.NewInvariantDefinition(
			id, targetID, phase, pointer, operator, expected,
		); err != nil {
			return nil, invalid(path, err)
		}

		result = append(result, SuiteInvariant{
			ID:          id,
			Target:      targetID,
			Phase:       phase,
			Path:        pointer,
			Operator:    operator,
			Expected:    valueOrZero(expected),
			HasExpected: expected != nil,
		})
	}

	return result, nil
}

func valueOrZero(value *model.JSONValue) model.JSONValue {
	if value == nil {
		return model.JSONValue{}
	}
	return *value
}
