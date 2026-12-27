package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestRunUsageErrors(t *testing.T) {
	tests := []struct {
		name string
		args []string
	}{
		{name: "no command"},
		{name: "unknown command", args: []string{"unknown"}},
		{name: "validate without suite", args: []string{"validate"}},
		{name: "validate wrong flag", args: []string{"validate", "--file", "suite.json"}},
		{name: "version with extra argument", args: []string{"version", "extra"}},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := run(test.args); got != 4 {
				t.Fatalf("run(%v) = %d, want 4", test.args, got)
			}
		})
	}
}

func TestRunValidateRejectsInvalidSuite(t *testing.T) {
	path := filepath.Join(t.TempDir(), "invalid.json")
	if err := os.WriteFile(path, []byte(`{"version":`), 0600); err != nil {
		t.Fatal(err)
	}

	if got := run([]string{"validate", "--suite", path}); got != 3 {
		t.Fatalf("run() = %d, want 3", got)
	}
}

func TestRunValidateRejectsMissingFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "missing.json")

	if got := run([]string{"validate", "--suite", path}); got != 3 {
		t.Fatalf("run() = %d, want 3", got)
	}
}

func TestRunValidateAcceptsValidSuite(t *testing.T) {
	const suite = `{
		"version": "1.0.0",
		"metadata": {"id": "suite-1", "name": "CLI test"},
		"targets": [
			{"id": "sut-1", "url": "http://127.0.0.1:8080/events", "method": "POST"}
		],
		"oracle": {
			"type": "http",
			"id": "oracle-1",
			"targets": [
				{"id": "sut-1", "url": "http://127.0.0.1:8081/state"}
			],
			"connection_timeout_ns": 1000000000,
			"max_response_bytes": 4096,
			"max_concurrent_requests": 2
		},
		"limits": {
			"run_timeout_ns": 10000000000,
			"connection_timeout_ns": 1000000000,
			"request_timeout_ns": 2000000000,
			"observation_timeout_ns": 2000000000,
			"max_payload_bytes": 4096,
			"max_response_bytes": 4096,
			"max_observation_bytes": 4096,
			"max_events": 10,
			"max_concurrent_requests": 4,
			"max_redirects": 2,
			"max_oracle_output_bytes": 4096,
			"max_report_bytes": 16384
		},
		"execution": {"max_scenarios": 4, "max_attempts": 20},
		"events": [
			{"id": "event-1", "version": 1, "payload": {"value": 42}}
		],
		"scenarios": [
			{
				"id": "scenario-1",
				"type": "duplicate",
				"events": ["event-1"],
				"targets": ["sut-1"],
				"parameters": {"repetitions": 2},
				"constraints": {
					"max_duration_ns": 5000000000,
					"max_deliveries": 5
				}
			}
		],
		"invariants": [
			{
				"id": "invariant-1",
				"target": "sut-1",
				"phase": "FINAL",
				"path": "/processed_count",
				"operator": "exists"
			}
		]
	}`

	path := filepath.Join(t.TempDir(), "suite.json")
	if err := os.WriteFile(path, []byte(suite), 0600); err != nil {
		t.Fatal(err)
	}

	if got := run([]string{"validate", "--suite", path}); got != 0 {
		t.Fatalf("run() = %d, want 0", got)
	}
}

func TestRunListAndDescribe(t *testing.T) {
	if got := run([]string{"list"}); got != 0 {
		t.Fatalf("list returned %d, want 0", got)
	}

	for _, scenario := range []string{
		"duplicate",
		"out-of-order",
		"ambiguous-ack",
		"concurrent",
	} {
		if got := run([]string{"describe", scenario}); got != 0 {
			t.Errorf("describe %q returned %d, want 0", scenario, got)
		}
	}

	if got := run([]string{"describe", "unknown"}); got != 4 {
		t.Errorf("unknown scenario returned %d, want 4", got)
	}

	if got := run([]string{"list", "extra"}); got != 4 {
		t.Errorf("list with extra argument returned %d, want 4", got)
	}

	if got := run([]string{"describe"}); got != 4 {
		t.Errorf("describe without scenario returned %d, want 4", got)
	}
}

func TestRunVersion(t *testing.T) {
	if got := run([]string{"version"}); got != 0 {
		t.Fatalf("version returned %d, want 0", got)
	}
}
