package evaluator

import (
	"errors"

	"github.com/log-ai-ru/event-reliability-kit/internal/model"
)

type DefaultEvaluator struct{}

func (DefaultEvaluator) Evaluate(
	definitions []model.InvariantDefinition,
	observations ObservationSet,
) ([]model.InvariantResult, error) {
	results := make([]model.InvariantResult, 0, len(definitions))
	seen := make(map[model.InvariantID]struct{}, len(definitions))

	for _, definition := range definitions {
		if _, exists := seen[definition.ID()]; exists {
			return nil, errors.New("duplicate invariant ID")
		}
		seen[definition.ID()] = struct{}{}

		observation, exists := observationFor(definition, observations)
		if !exists {
			result, err := model.NewInvariantResult(
				definition.ID(), model.InvariantError, nil,
				expectedPointer(definition), model.ErrorObservationInvalid,
			)
			if err != nil {
				return nil, err
			}
			results = append(results, result)
			continue
		}

		if observation.Status() != model.ObservationAcquired {
			category, ok := observation.ErrorCategory()
			if !ok {
				category = model.ErrorObservationInvalid
			}
			result, err := model.NewInvariantResult(
				definition.ID(), model.InvariantError, nil,
				expectedPointer(definition), category,
			)
			if err != nil {
				return nil, err
			}
			results = append(results, result)
			continue
		}

		state, ok := observation.State()
		if !ok || !state.IsValid() {
			result, err := model.NewInvariantResult(
				definition.ID(), model.InvariantError, nil,
				expectedPointer(definition), model.ErrorObservationInvalid,
			)
			if err != nil {
				return nil, err
			}
			results = append(results, result)
			continue
		}

		actual, resolveErr := resolvePointer(state, definition.Path())
		if resolveErr != nil && !errors.Is(resolveErr, errMissingValue) {
			return nil, resolveErr
		}

		var actualPointer *model.JSONValue
		if resolveErr == nil {
			actualPointer = &actual
		}

		expected := expectedPointer(definition)
		status := model.InvariantFailed

		if definition.Operator() == model.OperatorExists {
			if actualPointer != nil {
				status = model.InvariantPassed
			}
		} else if actualPointer != nil {
			passed, err := evaluateComparison(
				definition.Operator(), actual, *expected,
			)
			if err != nil {
				return nil, err
			}
			if passed {
				status = model.InvariantPassed
			}
		}

		result, err := model.NewInvariantResult(
			definition.ID(), status, actualPointer, expected, "",
		)
		if err != nil {
			return nil, err
		}
		results = append(results, result)
	}

	return results, nil
}

func observationFor(
	definition model.InvariantDefinition,
	observations ObservationSet,
) (model.Observation, bool) {
	var observation model.Observation
	var exists bool

	switch definition.Observation() {
	case model.ObservationInitial:
		observation, exists = observations.Initial[definition.TargetID()]
	case model.ObservationFinal:
		observation, exists = observations.Final[definition.TargetID()]
	default:
		return model.Observation{}, false
	}

	if !exists || observation.TargetID() != definition.TargetID() {
		return model.Observation{}, false
	}
	return observation, true
}

func expectedPointer(definition model.InvariantDefinition) *model.JSONValue {
	value, exists := definition.Expected()
	if !exists {
		return nil
	}
	return &value
}

func evaluateComparison(
	operator model.InvariantOperator,
	actual model.JSONValue,
	expected model.JSONValue,
) (bool, error) {
	switch operator {
	case model.OperatorEQ, model.OperatorNEQ:
		equal, err := equalJSON(actual, expected)
		if operator == model.OperatorNEQ {
			return !equal, err
		}
		return equal, err

	case model.OperatorGT, model.OperatorGTE,
		model.OperatorLT, model.OperatorLTE:
		if actual.Kind() != model.JSONKindNumber ||
			expected.Kind() != model.JSONKindNumber {
			return false, nil
		}

		comparison, err := compareNumbers(actual, expected)
		if err != nil {
			return false, err
		}

		switch operator {
		case model.OperatorGT:
			return comparison > 0, nil
		case model.OperatorGTE:
			return comparison >= 0, nil
		case model.OperatorLT:
			return comparison < 0, nil
		default:
			return comparison <= 0, nil
		}

	default:
		return false, errors.New("unsupported invariant operator")
	}
}
