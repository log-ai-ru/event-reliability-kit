package config

import (
	"errors"

	"github.com/log-ai-ru/event-reliability-kit/internal/model"
)

func decodeEvents(value any, limits SuiteLimits) ([]SuiteEvent, error) {
	array, err := requireArray(value, "events")
	if err != nil {
		return nil, err
	}
	if len(array) == 0 {
		return nil, invalid("events", errors.New("at least one event is required"))
	}
	if uint64(len(array)) > limits.MaxEvents {
		return nil, invalid("events", errors.New("event count exceeds limits.max_events"))
	}

	result := make([]SuiteEvent, 0, len(array))
	seen := make(map[model.EventID]struct{}, len(array))

	for i, raw := range array {
		path := indexedPath("events", i)
		object, err := requireObject(raw, path)
		if err != nil {
			return nil, err
		}
		if err := rejectUnknownFields(object, path, "id", "version", "payload"); err != nil {
			return nil, err
		}
		if err := requireFields(object, path, "id", "version", "payload"); err != nil {
			return nil, err
		}

		idText, err := requireString(object["id"], path+".id")
		if err != nil {
			return nil, err
		}
		if idText == "" {
			return nil, invalid(path+".id", errors.New("event ID must not be empty"))
		}

		id := model.EventID(idText)
		if _, exists := seen[id]; exists {
			return nil, invalid(path+".id", errors.New("duplicate event ID"))
		}
		seen[id] = struct{}{}

		version, err := requireUint64(object["version"], path+".version")
		if err != nil {
			return nil, err
		}

		payload, err := toModelJSONValue(object["payload"])
		if err != nil {
			return nil, invalid(path+".payload", err)
		}
		if uint64(len(payload.CanonicalBytes())) > limits.MaxPayloadBytes {
			return nil, invalid(path+".payload", errors.New("serialized payload exceeds limits.max_payload_bytes"))
		}

		if _, err := model.NewLogicalEvent(id, version, payload); err != nil {
			return nil, invalid(path, err)
		}

		result = append(result, SuiteEvent{
			ID:      id,
			Version: version,
			Payload: payload,
		})
	}

	return result, nil
}
