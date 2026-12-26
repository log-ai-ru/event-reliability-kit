package config

import (
	"encoding/json"
	"errors"
	"testing"
)

func TestDecodeStrictJSON(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		wantErr bool
	}{
		{"object", `{"name":"erk"}`, false},
		{"nested object", `{"a":{"b":1}}`, false},
		{"array", `[1,2,3]`, false},
		{"null", `null`, false},
		{"duplicate top-level key", `{"a":1,"a":2}`, true},
		{"duplicate nested key", `{"a":{"b":1,"b":2}}`, true},
		{"duplicate key in array object", `[{"x":1,"x":2}]`, true},
		{"multiple values", `{} {}`, true},
		{"trailing data", `{} invalid`, true},
		{"malformed JSON", `{"a":`, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := decodeStrictJSON([]byte(tt.input))
			if (err != nil) != tt.wantErr {
				t.Fatalf("decodeStrictJSON() error = %v, wantErr %v", err, tt.wantErr)
			}
			if errors.Is(err, ErrDuplicateKey) && !tt.wantErr {
				t.Fatal("unexpected duplicate-key error")
			}
		})
	}
}

func TestDecodeStrictJSONPreservesNumber(t *testing.T) {
	const input = `{"n":9007199254740993123456789}`

	value, err := decodeStrictJSON([]byte(input))
	if err != nil {
		t.Fatal(err)
	}

	object, ok := value.(map[string]any)
	if !ok {
		t.Fatalf("value type = %T, want map[string]any", value)
	}

	number, ok := object["n"].(json.Number)
	if !ok {
		t.Fatalf("number type = %T, want json.Number", object["n"])
	}

	if got, want := number.String(), "9007199254740993123456789"; got != want {
		t.Fatalf("number = %s, want %s", got, want)
	}
}
