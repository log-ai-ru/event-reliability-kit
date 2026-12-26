package config

import (
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"
)

func requireObject(value any, path string) (map[string]any, error) {
	object, ok := value.(map[string]any)
	if !ok || object == nil {
		return nil, invalid(path, errors.New("must be a JSON object"))
	}
	return object, nil
}

func requireArray(value any, path string) ([]any, error) {
	array, ok := value.([]any)
	if !ok {
		return nil, invalid(path, errors.New("must be a JSON array"))
	}
	return array, nil
}

func requireString(value any, path string) (string, error) {
	result, ok := value.(string)
	if !ok {
		return "", invalid(path, errors.New("must be a string"))
	}
	return result, nil
}

func requireUint64(value any, path string) (uint64, error) {
	number, ok := value.(json.Number)
	if !ok {
		return 0, invalid(path, errors.New("must be an unsigned integer"))
	}

	raw := number.String()
	if raw == "" || strings.ContainsAny(raw, ".eE+-") {
		return 0, invalid(path, errors.New("must be an unsigned integer"))
	}

	result, err := strconv.ParseUint(raw, 10, 64)
	if err != nil || result == 0 {
		return 0, invalid(path, errors.New("must be a positive uint64"))
	}
	return result, nil
}

func requireFields(object map[string]any, path string, fields ...string) error {
	for _, field := range fields {
		if _, exists := object[field]; !exists {
			return invalid(path+"."+field, errors.New("required field is missing"))
		}
	}
	return nil
}

func rejectUnknownFields(object map[string]any, path string, allowed ...string) error {
	known := make(map[string]struct{}, len(allowed))
	for _, field := range allowed {
		known[field] = struct{}{}
	}

	for field := range object {
		if _, exists := known[field]; !exists {
			return invalid(path+"."+field, fmt.Errorf("unknown field %q", field))
		}
	}
	return nil
}
