package config

import (
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

func TestLoadSuiteFileWithDigest(t *testing.T) {
	data := []byte(`{
		"version":"1.0.0",
		"metadata":{"id":"digest-test","name":"Digest test"},
		"targets":[{"id":"sut","url":"http://127.0.0.1:8080/events","method":"POST"}],
		"oracle":{
			"type":"http",
			"id":"oracle",
			"targets":[{"id":"sut","url":"http://127.0.0.1:8080/state"}],
			"connection_timeout_ns":1000000000,
			"max_response_bytes":4096,
			"max_concurrent_requests":1
		},
		"limits":{
			"run_timeout_ns":10000000000,
			"connection_timeout_ns":1000000000,
			"request_timeout_ns":1000000000,
			"observation_timeout_ns":1000000000,
			"max_payload_bytes":4096,
			"max_response_bytes":4096,
			"max_observation_bytes":4096,
			"max_events":10,
			"max_concurrent_requests":2,
			"max_redirects":1,
			"max_oracle_output_bytes":4096,
			"max_report_bytes":65536
		},
		"execution":{"max_scenarios":1,"max_attempts":2},
		"events":[{"id":"event-1","version":1,"payload":{"value":1}}],
		"scenarios":[{
			"id":"scenario-1",
			"type":"duplicate",
			"events":["event-1"],
			"targets":["sut"],
			"parameters":{"repetitions":2},
			"constraints":{"max_duration_ns":5000000000,"max_deliveries":2}
		}],
		"invariants":[{
			"id":"invariant-1",
			"target":"sut",
			"phase":"FINAL",
			"path":"/processed_count",
			"operator":"eq",
			"expected":2
		}]
	}`)

	path := filepath.Join(t.TempDir(), "suite.json")
	if err := os.WriteFile(path, data, 0600); err != nil {
		t.Fatal(err)
	}

	_, digest, err := LoadSuiteFileWithDigest(path, LoadOptions{})
	if err != nil {
		t.Fatalf("LoadSuiteFileWithDigest() error = %v", err)
	}

	expected := fmt.Sprintf("sha256:%x", sha256.Sum256(data))
	if digest != expected {
		t.Fatalf("digest = %q, want %q", digest, expected)
	}

	_, secondDigest, err := LoadSuiteFileWithDigest(path, LoadOptions{})
	if err != nil {
		t.Fatalf("second LoadSuiteFileWithDigest() error = %v", err)
	}
	if secondDigest != digest {
		t.Fatalf("digest changed: first %q, second %q", digest, secondDigest)
	}
}

func TestLoadSuiteFileWithDigestRejectsOversizedFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "suite.json")
	if err := os.WriteFile(path, []byte(`{"version":"1.0.0"}`), 0600); err != nil {
		t.Fatal(err)
	}

	_, _, err := LoadSuiteFileWithDigest(path, LoadOptions{MaxBytes: 4})
	if err == nil {
		t.Fatal("expected oversized suite error")
	}
}
