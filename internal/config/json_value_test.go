package config

import (
	"encoding/json"
	"testing"

	"github.com/log-ai-ru/event-reliability-kit/internal/model"
)

func TestToModelJSONValuePreservesLargeNumbers(t *testing.T) {
	input := map[string]any{
		"id": "event-1",
		"payload": map[string]any{
			"sequence": json.Number("900719925474099312345"),
		},
	}

	value, err := toModelJSONValue(input)
	if err != nil {
		t.Fatal(err)
	}

	payload, ok := value.Lookup("payload")
	if !ok {
		t.Fatal("payload is missing")
	}

	sequence, ok := payload.Lookup("sequence")
	if !ok {
		t.Fatal("sequence is missing")
	}

	if sequence.Kind() != model.JSONKindNumber {
		t.Fatalf("expected number, got %v", sequence.Kind())
	}

	got, ok := sequence.NumberString()
	if !ok {
		t.Fatal("could not read number string")
	}
	if got != "900719925474099312345" {
		t.Fatalf("number precision lost: got %q", got)
	}
}

func TestToModelJSONValueRejectsFloat64(t *testing.T) {
	_, err := toModelJSONValue(map[string]any{
		"nested": []any{map[string]any{"value": float64(1.5)}},
	})
	if err == nil {
		t.Fatal("expected float64 to be rejected")
	}
}
