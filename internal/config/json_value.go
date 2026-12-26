package config

import (
	"encoding/json"
	"fmt"

	"github.com/log-ai-ru/event-reliability-kit/internal/model"
)

func toModelJSONValue(value any) (model.JSONValue, error) {
	if err := validateDecodedJSONValue(value); err != nil {
		return model.JSONValue{}, err
	}

	data, err := json.Marshal(value)
	if err != nil {
		return model.JSONValue{}, fmt.Errorf("encode JSON value: %w", err)
	}

	result, err := model.ParseJSONValue(data, uint64(len(data)))
	if err != nil {
		return model.JSONValue{}, fmt.Errorf("parse model JSON value: %w", err)
	}

	return result, nil
}

func validateDecodedJSONValue(value any) error {
	switch v := value.(type) {
	case nil, bool, string, json.Number:
		return nil
	case []any:
		for i, item := range v {
			if err := validateDecodedJSONValue(item); err != nil {
				return fmt.Errorf("array element %d: %w", i, err)
			}
		}
		return nil
	case map[string]any:
		for key, item := range v {
			if err := validateDecodedJSONValue(item); err != nil {
				return fmt.Errorf("object field %q: %w", key, err)
			}
		}
		return nil
	default:
		return fmt.Errorf("unsupported decoded JSON value type %T", value)
	}
}
