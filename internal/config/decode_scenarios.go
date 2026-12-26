package config

import (
	"errors"
	"fmt"
	"math"
	"time"

	"github.com/log-ai-ru/event-reliability-kit/internal/evidence"
	"github.com/log-ai-ru/event-reliability-kit/internal/model"
)

func decodeScenarios(
	value any,
	events []SuiteEvent,
	targets []SuiteTarget,
	execution SuiteExecution,
) ([]SuiteScenario, error) {
	array, err := requireArray(value, "scenarios")
	if err != nil {
		return nil, err
	}
	if len(array) == 0 {
		return nil, invalid("scenarios", errors.New("at least one scenario is required"))
	}
	if uint64(len(array)) > execution.MaxScenarios {
		return nil, invalid("scenarios", errors.New("scenario count exceeds execution.max_scenarios"))
	}

	eventIDs := make(map[model.EventID]struct{}, len(events))
	for _, event := range events {
		eventIDs[event.ID] = struct{}{}
	}
	targetIDs := make(map[model.TargetID]struct{}, len(targets))
	for _, target := range targets {
		targetIDs[target.ID] = struct{}{}
	}

	result := make([]SuiteScenario, 0, len(array))
	seen := make(map[model.ScenarioID]struct{}, len(array))
	var totalAttempts uint64

	for i, raw := range array {
		path := indexedPath("scenarios", i)
		object, err := requireObject(raw, path)
		if err != nil {
			return nil, err
		}
		if err := rejectUnknownFields(object, path,
			"id", "type", "events", "targets", "parameters", "constraints"); err != nil {
			return nil, err
		}
		if err := requireFields(object, path,
			"id", "type", "events", "targets", "parameters", "constraints"); err != nil {
			return nil, err
		}

		idText, err := requireString(object["id"], path+".id")
		if err != nil {
			return nil, err
		}
		if idText == "" {
			return nil, invalid(path+".id", errors.New("scenario ID must not be empty"))
		}
		id := model.ScenarioID(idText)
		if _, exists := seen[id]; exists {
			return nil, invalid(path+".id", errors.New("duplicate scenario ID"))
		}
		seen[id] = struct{}{}

		scenarioType, err := requireString(object["type"], path+".type")
		if err != nil {
			return nil, err
		}

		scenarioEvents, err := decodeIDArray[model.EventID](
			object["events"], path+".events", eventIDs,
		)
		if err != nil {
			return nil, err
		}
		scenarioTargets, err := decodeIDArray[model.TargetID](
			object["targets"], path+".targets", targetIDs,
		)
		if err != nil {
			return nil, err
		}

		parameters, err := requireObject(object["parameters"], path+".parameters")
		if err != nil {
			return nil, err
		}
		constraintsObject, err := requireObject(object["constraints"], path+".constraints")
		if err != nil {
			return nil, err
		}
		if err := rejectUnknownFields(constraintsObject,
			path+".constraints", "max_duration_ns", "max_deliveries"); err != nil {
			return nil, err
		}
		if err := requireFields(constraintsObject,
			path+".constraints", "max_duration_ns", "max_deliveries"); err != nil {
			return nil, err
		}

		maxDuration, err := requireUint64(
			constraintsObject["max_duration_ns"], path+".constraints.max_duration_ns",
		)
		if err != nil {
			return nil, err
		}
		if err := validateDurationNS(maxDuration, path+".constraints.max_duration_ns"); err != nil {
			return nil, err
		}

		maxDeliveries, err := requireUint64(
			constraintsObject["max_deliveries"], path+".constraints.max_deliveries",
		)
		if err != nil {
			return nil, err
		}

		_, err = evidence.NewScenarioConstraints(maxDuration, maxDeliveries)
		if err != nil {
			return nil, invalid(path+".constraints", err)
		}

		attempts, err := validateScenarioParameters(
			scenarioType, scenarioEvents, scenarioTargets, parameters,
			maxDuration, maxDeliveries, path+".parameters",
		)
		if err != nil {
			return nil, err
		}
		if attempts > math.MaxUint64-totalAttempts {
			return nil, invalid("scenarios", errors.New("total attempt count overflows uint64"))
		}
		totalAttempts += attempts
		if totalAttempts > execution.MaxAttempts {
			return nil, invalid("scenarios", errors.New("planned attempts exceed execution.max_attempts"))
		}

		parametersJSON, err := toModelJSONValue(parameters)
		if err != nil {
			return nil, invalid(path+".parameters", err)
		}

		result = append(result, SuiteScenario{
			ID:         id,
			Type:       scenarioType,
			Events:     scenarioEvents,
			Targets:    scenarioTargets,
			Parameters: parametersJSON,
			Constraints: SuiteScenarioConstraints{
				MaxDurationNS: maxDuration,
				MaxDeliveries: maxDeliveries,
			},
		})
	}

	return result, nil
}

func decodeIDArray[T ~string](
	value any,
	path string,
	known map[T]struct{},
) ([]T, error) {
	array, err := requireArray(value, path)
	if err != nil {
		return nil, err
	}
	if len(array) == 0 {
		return nil, invalid(path, errors.New("must contain at least one ID"))
	}

	result := make([]T, 0, len(array))
	seen := make(map[T]struct{}, len(array))

	for i, raw := range array {
		text, err := requireString(raw, indexedPath(path, i))
		if err != nil {
			return nil, err
		}
		if text == "" {
			return nil, invalid(indexedPath(path, i), errors.New("ID must not be empty"))
		}
		id := T(text)
		if _, exists := seen[id]; exists {
			return nil, invalid(indexedPath(path, i), errors.New("duplicate ID"))
		}
		if _, exists := known[id]; !exists {
			return nil, invalid(indexedPath(path, i), fmt.Errorf("unknown ID %q", text))
		}
		seen[id] = struct{}{}
		result = append(result, id)
	}

	return result, nil
}

func validateScenarioParameters(
	scenarioType string,
	events []model.EventID,
	targets []model.TargetID,
	parameters map[string]any,
	maxDuration uint64,
	maxDeliveries uint64,
	path string,
) (uint64, error) {
	if len(targets) != 1 {
		return 0, invalid(path, errors.New("MVP scenarios require exactly one target"))
	}

	switch scenarioType {
	case "duplicate":
		if len(events) != 1 {
			return 0, invalid(path, errors.New("duplicate requires exactly one event"))
		}
		if err := rejectUnknownFields(parameters, path, "repetitions"); err != nil {
			return 0, err
		}
		if err := requireFields(parameters, path, "repetitions"); err != nil {
			return 0, err
		}
		repetitions, err := requireUint64(parameters["repetitions"], path+".repetitions")
		if err != nil {
			return 0, err
		}
		if repetitions > maxDeliveries {
			return 0, invalid(path+".repetitions", errors.New("repetitions exceeds max_deliveries"))
		}
		return repetitions, nil

	case "out-of-order":
		if len(events) < 2 {
			return 0, invalid(path, errors.New("out-of-order requires at least two events"))
		}
		if uint64(len(events)) > maxDeliveries {
			return 0, invalid(path, errors.New("event count exceeds max_deliveries"))
		}
		if err := rejectUnknownFields(parameters, path, "delivery_order"); err != nil {
			return 0, err
		}
		if err := requireFields(parameters, path, "delivery_order"); err != nil {
			return 0, err
		}
		order, err := decodeIDArray[model.EventID](
			parameters["delivery_order"], path+".delivery_order",
			func() map[model.EventID]struct{} {
				known := make(map[model.EventID]struct{}, len(events))
				for _, event := range events {
					known[event] = struct{}{}
				}
				return known
			}(),
		)
		if err != nil {
			return 0, err
		}
		if len(order) != len(events) {
			return 0, invalid(path+".delivery_order", errors.New("order must contain every event exactly once"))
		}
		same := true
		for i := range events {
			if order[i] != events[i] {
				same = false
				break
			}
		}
		if same {
			return 0, invalid(path+".delivery_order", errors.New("delivery order must differ from input order"))
		}
		return uint64(len(events)), nil

	case "ambiguous-ack":
		if len(events) != 1 {
			return 0, invalid(path, errors.New("ambiguous-ack requires exactly one event"))
		}
		if maxDeliveries < 2 {
			return 0, invalid(path, errors.New("ambiguous-ack requires max_deliveries of at least 2"))
		}
		if len(parameters) != 0 {
			return 0, invalid(path, errors.New("ambiguous-ack does not accept parameters"))
		}
		return 2, nil

	case "concurrent":
		if len(events) < 2 {
			return 0, invalid(path, errors.New("concurrent requires at least two events"))
		}
		if uint64(len(events)) > maxDeliveries {
			return 0, invalid(path, errors.New("event count exceeds max_deliveries"))
		}
		if err := rejectUnknownFields(parameters, path,
			"min_overlap_attempts", "min_overlap_duration"); err != nil {
			return 0, err
		}
		if err := requireFields(parameters, path,
			"min_overlap_attempts", "min_overlap_duration"); err != nil {
			return 0, err
		}
		minAttempts, err := requireUint64(
			parameters["min_overlap_attempts"], path+".min_overlap_attempts",
		)
		if err != nil {
			return 0, err
		}
		if minAttempts < 2 || minAttempts > uint64(len(events)) {
			return 0, invalid(path+".min_overlap_attempts", errors.New("must be between 2 and event count"))
		}
		durationText, err := requireString(
			parameters["min_overlap_duration"], path+".min_overlap_duration",
		)
		if err != nil {
			return 0, err
		}
		duration, err := time.ParseDuration(durationText)
		if err != nil || duration <= 0 {
			return 0, invalid(path+".min_overlap_duration", errors.New("must be a positive Go duration"))
		}
		if uint64(duration) > maxDuration {
			return 0, invalid(path+".min_overlap_duration", errors.New("duration exceeds max_duration_ns"))
		}
		return uint64(len(events)), nil

	default:
		return 0, invalid(path, fmt.Errorf("unsupported scenario type %q", scenarioType))
	}
}
