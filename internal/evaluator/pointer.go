package evaluator

import (
	"errors"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/log-ai-ru/event-reliability-kit/internal/model"
)

var errMissingValue = errors.New("JSON Pointer does not resolve to a value")

func resolvePointer(root model.JSONValue, pointer string) (model.JSONValue, error) {
	if !root.IsValid() {
		return model.JSONValue{}, errors.New("root JSON value is invalid")
	}
	if !utf8.ValidString(pointer) {
		return model.JSONValue{}, errors.New("JSON Pointer is not valid UTF-8")
	}
	if pointer == "" {
		return root, nil
	}
	if pointer[0] != '/' {
		return model.JSONValue{}, errors.New("JSON Pointer must begin with '/'")
	}

	current := root
	for _, rawToken := range strings.Split(pointer[1:], "/") {
		token, err := decodePointerToken(rawToken)
		if err != nil {
			return model.JSONValue{}, err
		}

		switch current.Kind() {
		case model.JSONKindObject:
			value, exists := current.Lookup(token)
			if !exists {
				return model.JSONValue{}, errMissingValue
			}
			current = value

		case model.JSONKindArray:
			index, err := parseArrayIndex(token)
			if err != nil {
				return model.JSONValue{}, errMissingValue
			}
			elements := current.Elements()
			if index >= uint64(len(elements)) {
				return model.JSONValue{}, errMissingValue
			}
			current = elements[index]

		default:
			return model.JSONValue{}, errMissingValue
		}
	}

	return current, nil
}

func decodePointerToken(token string) (string, error) {
	var result strings.Builder
	result.Grow(len(token))

	for i := 0; i < len(token); i++ {
		if token[i] != '~' {
			result.WriteByte(token[i])
			continue
		}
		if i+1 >= len(token) {
			return "", errors.New("JSON Pointer contains incomplete escape")
		}
		i++
		switch token[i] {
		case '0':
			result.WriteByte('~')
		case '1':
			result.WriteByte('/')
		default:
			return "", errors.New("JSON Pointer contains invalid escape")
		}
	}
	return result.String(), nil
}

func parseArrayIndex(token string) (uint64, error) {
	if token == "" || token == "-" {
		return 0, errors.New("invalid JSON array index")
	}
	if len(token) > 1 && token[0] == '0' {
		return 0, errors.New("JSON array index has a leading zero")
	}
	for i := 0; i < len(token); i++ {
		if token[i] < '0' || token[i] > '9' {
			return 0, errors.New("invalid JSON array index")
		}
	}
	index, err := strconv.ParseUint(token, 10, 64)
	if err != nil {
		return 0, errors.New("JSON array index is out of range")
	}
	return index, nil
}
