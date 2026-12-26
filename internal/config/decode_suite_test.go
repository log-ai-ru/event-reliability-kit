package config

import (
	"encoding/json"
	"errors"
	"testing"
)

func validSuiteFixture() map[string]any {
	return map[string]any{
		"version": SuiteFormatVersion,
		"metadata": map[string]any{
			"id":   "suite-1",
			"name": "Configuration test",
		},
		"targets": []any{
			map[string]any{
				"id":     "sut-1",
				"url":    "http://127.0.0.1:8080/events",
				"method": "POST",
			},
		},
		"oracle": map[string]any{
			"type":                    "http",
			"id":                      "oracle-1",
			"targets":                 []any{map[string]any{"id": "sut-1", "url": "http://127.0.0.1:8081/state"}},
			"connection_timeout_ns":   json.Number("1000000000"),
			"max_response_bytes":      json.Number("4096"),
			"max_concurrent_requests": json.Number("2"),
		},
		"limits": map[string]any{
			"run_timeout_ns":          json.Number("10000000000"),
			"connection_timeout_ns":   json.Number("1000000000"),
			"request_timeout_ns":      json.Number("2000000000"),
			"observation_timeout_ns":  json.Number("2000000000"),
			"max_payload_bytes":       json.Number("4096"),
			"max_response_bytes":      json.Number("4096"),
			"max_observation_bytes":   json.Number("4096"),
			"max_events":              json.Number("10"),
			"max_concurrent_requests": json.Number("4"),
			"max_redirects":           json.Number("2"),
			"max_oracle_output_bytes": json.Number("4096"),
			"max_report_bytes":        json.Number("16384"),
		},
		"execution": map[string]any{
			"max_scenarios": json.Number("4"),
			"max_attempts":  json.Number("20"),
		},
		"events": []any{
			map[string]any{
				"id":      "event-1",
				"version": json.Number("1"),
				"payload": map[string]any{"value": json.Number("42")},
			},
		},
		"scenarios": []any{
			map[string]any{
				"id":      "scenario-1",
				"type":    "duplicate",
				"events":  []any{"event-1"},
				"targets": []any{"sut-1"},
				"parameters": map[string]any{
					"repetitions": json.Number("2"),
				},
				"constraints": map[string]any{
					"max_duration_ns": json.Number("5000000000"),
					"max_deliveries":  json.Number("5"),
				},
			},
		},
		"invariants": []any{
			map[string]any{
				"id":       "invariant-1",
				"target":   "sut-1",
				"phase":    "FINAL",
				"path":     "/processed_count",
				"operator": "exists",
			},
		},
	}
}

func TestDecodeSuiteValid(t *testing.T) {
	suite, err := decodeSuite(validSuiteFixture())
	if err != nil {
		t.Fatalf("decodeSuite() error = %v", err)
	}

	if suite.Metadata.ID != "suite-1" {
		t.Fatalf("unexpected suite ID: %q", suite.Metadata.ID)
	}
	if len(suite.Targets) != 1 || len(suite.Events) != 1 ||
		len(suite.Scenarios) != 1 || len(suite.Invariants) != 1 {
		t.Fatal("decoded suite has unexpected collection sizes")
	}
}

func TestDecodeSuiteRejectsInvalidInput(t *testing.T) {
	tests := []struct {
		name   string
		mutate func(map[string]any)
	}{
		{
			name: "unknown root field",
			mutate: func(root map[string]any) {
				root["unexpected"] = true
			},
		},
		{
			name: "null metadata",
			mutate: func(root map[string]any) {
				root["metadata"] = nil
			},
		},
		{
			name: "unsupported version",
			mutate: func(root map[string]any) {
				root["version"] = "99.0.0"
			},
		},
		{
			name: "duplicate event ID",
			mutate: func(root map[string]any) {
				events := root["events"].([]any)
				events = append(events, events[0])
				root["events"] = events
			},
		},
		{
			name: "unknown scenario event",
			mutate: func(root map[string]any) {
				scenarios := root["scenarios"].([]any)
				scenarios[0].(map[string]any)["events"] = []any{"missing"}
			},
		},
		{
			name: "exists with explicit null expected",
			mutate: func(root map[string]any) {
				invariants := root["invariants"].([]any)
				invariants[0].(map[string]any)["expected"] = nil
			},
		},
		{
			name: "fractional integer",
			mutate: func(root map[string]any) {
				limits := root["limits"].(map[string]any)
				limits["max_events"] = json.Number("1.5")
			},
		},
		{
			name: "duplicate invariant ID",
			mutate: func(root map[string]any) {
				invariants := root["invariants"].([]any)
				invariants = append(invariants, invariants[0])
				root["invariants"] = invariants
			},
		},
		{
			name: "invalid SUT URL",
			mutate: func(root map[string]any) {
				targets := root["targets"].([]any)
				targets[0].(map[string]any)["url"] = "file:///etc/passwd"
			},
		},
		{
			name: "invalid Oracle URL",
			mutate: func(root map[string]any) {
				oracle := root["oracle"].(map[string]any)
				targets := oracle["targets"].([]any)
				targets[0].(map[string]any)["url"] = "http://user:pass@127.0.0.1/state"
			},
		},
		{
			name: "lowercase HTTP method",
			mutate: func(root map[string]any) {
				targets := root["targets"].([]any)
				targets[0].(map[string]any)["method"] = "post"
			},
		},
		{
			name: "control character in SUT header",
			mutate: func(root map[string]any) {
				targets := root["targets"].([]any)
				targets[0].(map[string]any)["headers"] = map[string]any{
					"X-Test": []any{"value\rforbidden"},
				}
			},
		},
		{
			name: "reserved Oracle header",
			mutate: func(root map[string]any) {
				oracle := root["oracle"].(map[string]any)
				targets := oracle["targets"].([]any)
				targets[0].(map[string]any)["headers"] = map[string]any{
					"X-ERK-Run-ID": []any{"operator-value"},
				}
			},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			root := validSuiteFixture()
			test.mutate(root)

			if _, err := decodeSuite(root); err == nil {
				t.Fatal("decodeSuite() unexpectedly succeeded")
			}
		})
	}
}

func TestDecodeSuiteUnsupportedVersionError(t *testing.T) {
	root := validSuiteFixture()
	root["version"] = "99.0.0"

	_, err := decodeSuite(root)
	if !errors.Is(err, ErrUnsupportedVersion) {
		t.Fatalf("expected ErrUnsupportedVersion, got %v", err)
	}
}

func TestDecodeSuiteRejectsOutOfRangeLimits(t *testing.T) {
	tests := []struct {
		name  string
		field string
		value json.Number
	}{
		{
			name:  "run timeout exceeds int64",
			field: "run_timeout_ns",
			value: json.Number("9223372036854775808"),
		},
		{
			name:  "response size reaches int64 limit",
			field: "max_response_bytes",
			value: json.Number("9223372036854775807"),
		},
		{
			name:  "concurrency exceeds platform int",
			field: "max_concurrent_requests",
			value: json.Number("18446744073709551615"),
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			root := validSuiteFixture()
			limits := root["limits"].(map[string]any)
			limits[test.field] = test.value

			if _, err := decodeSuite(root); err == nil {
				t.Fatal("decodeSuite() unexpectedly accepted out-of-range value")
			}
		})
	}
}
