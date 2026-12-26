package config

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
)

func decodeStrictJSON(data []byte) (any, error) {
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.UseNumber()

	value, err := decodeJSONValue(dec)
	if err != nil {
		return nil, err
	}

	if _, err := dec.Token(); err != io.EOF {
		if err == nil {
			return nil, fmt.Errorf("multiple JSON values")
		}
		return nil, fmt.Errorf("trailing JSON data: %w", err)
	}

	return value, nil
}

func decodeJSONValue(dec *json.Decoder) (any, error) {
	token, err := dec.Token()
	if err != nil {
		return nil, err
	}

	switch value := token.(type) {
	case json.Delim:
		switch value {
		case '{':
			object := make(map[string]any)

			for dec.More() {
				keyToken, err := dec.Token()
				if err != nil {
					return nil, err
				}

				key, ok := keyToken.(string)
				if !ok {
					return nil, fmt.Errorf("JSON object key is not a string")
				}
				if _, exists := object[key]; exists {
					return nil, fmt.Errorf("%w: %q", ErrDuplicateKey, key)
				}

				member, err := decodeJSONValue(dec)
				if err != nil {
					return nil, fmt.Errorf("object key %q: %w", key, err)
				}
				object[key] = member
			}

			if _, err := dec.Token(); err != nil {
				return nil, err
			}
			return object, nil

		case '[':
			var array []any

			for dec.More() {
				element, err := decodeJSONValue(dec)
				if err != nil {
					return nil, err
				}
				array = append(array, element)
			}

			if _, err := dec.Token(); err != nil {
				return nil, err
			}
			return array, nil

		default:
			return nil, fmt.Errorf("unexpected JSON delimiter %q", value)
		}

	default:
		return token, nil
	}
}
