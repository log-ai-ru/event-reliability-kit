package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync/atomic"
	"testing"
)

func TestRunCommandWritesReports(t *testing.T) {
	var processed atomic.Uint64

	mux := http.NewServeMux()

	mux.HandleFunc("/events", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}

		processed.Add(1)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"status":"accepted"}`))
	})

	mux.HandleFunc("/state", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]uint64{
			"processed_count": processed.Load(),
		})
	})

	server := httptest.NewServer(mux)
	defer server.Close()

	outputDir := filepath.Join(t.TempDir(), "reports")
	suitePath := filepath.Join(t.TempDir(), "suite.json")

	suite := fmt.Sprintf(`{
		"version": "1.0.0",
		"metadata": {
			"id": "run-integration-test",
			"name": "CLI integration test"
		},
		"targets": [
			{
				"id": "sut-1",
				"url": %q,
				"method": "POST"
			}
		],
		"oracle": {
			"type": "http",
			"id": "oracle-1",
			"targets": [
				{
					"id": "sut-1",
					"url": %q
				}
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
			"max_events": 1000,
			"max_concurrent_requests": 4,
			"max_redirects": 2,
			"max_oracle_output_bytes": 4096,
			"max_report_bytes": 16384
		},
		"execution": {
			"max_scenarios": 4,
			"max_attempts": 20
		},
		"events": [
			{
				"id": "event-1",
				"version": 1,
				"payload": {
					"operation_id": "synthetic-operation-1"
				}
			}
		],
		"scenarios": [
			{
				"id": "scenario-1",
				"type": "duplicate",
				"events": ["event-1"],
				"targets": ["sut-1"],
				"parameters": {
					"repetitions": 2
				},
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
				"operator": "eq",
                "expected": 2
			}
		]
	}`, server.URL+"/events", server.URL+"/state")

	if err := os.WriteFile(suitePath, []byte(suite), 0600); err != nil {
		t.Fatal(err)
	}

	code := runCommand([]string{
		"--suite", suitePath,
		"--output-dir", outputDir,
		"--format", "json,markdown",
		"--seed", "1",
	})

	if code != 0 {
		t.Fatalf("runCommand() = %d, want 0", code)
	}

	if got := processed.Load(); got != 2 {
		t.Fatalf("processed events = %d, want 2", got)
	}

	entries, err := os.ReadDir(outputDir)
	if err != nil {
		t.Fatalf("read report directory: %v", err)
	}

	if len(entries) != 2 {
		t.Fatalf("report files = %d, want 2", len(entries))
	}

	var jsonPath string

	for _, entry := range entries {
		if entry.IsDir() {
			t.Fatalf("unexpected directory: %s", entry.Name())
		}

		switch filepath.Ext(entry.Name()) {
		case ".json":
			jsonPath = filepath.Join(outputDir, entry.Name())
		case ".md":
		default:
			t.Fatalf("unexpected report file: %s", entry.Name())
		}

		info, err := entry.Info()
		if err != nil {
			t.Fatal(err)
		}

		if runtime.GOOS != "windows" && info.Mode().Perm() != 0600 {
			t.Errorf("%s permissions = %04o, want 0600",
				entry.Name(), info.Mode().Perm())
		}
	}

	if jsonPath == "" {
		t.Fatal("JSON report was not created")
	}

	data, err := os.ReadFile(jsonPath)
	if err != nil {
		t.Fatal(err)
	}

	var document struct {
		Version   string `json:"report_version"`
		RunID     string `json:"run_id"`
		Status    string `json:"status"`
		Scenarios []struct {
			ID     string `json:"id"`
			Status string `json:"status"`
		} `json:"scenarios"`
		Invariants []struct {
			ID     string `json:"id"`
			Status string `json:"status"`
		} `json:"invariants"`
	}

	if err := json.Unmarshal(data, &document); err != nil {
		t.Fatalf("decode JSON report: %v", err)
	}

	if document.Version != "1.0.0" {
		t.Errorf("report version = %q, want 1.0.0", document.Version)
	}

	if document.RunID == "" {
		t.Fatal("report run_id is empty")
	}

	if document.Status != "PASS" {
		t.Errorf("report status = %q, want PASS", document.Status)
	}

	if len(document.Scenarios) != 1 || document.Scenarios[0].Status != "PASSED" {
		t.Errorf("scenario results = %+v, want one PASS scenario", document.Scenarios)
	}

	if len(document.Invariants) != 1 || document.Invariants[0].Status != "PASS" {
		t.Errorf("invariant results = %+v, want one PASS invariant", document.Invariants)
	}

	for _, entry := range entries {
		if filepath.Ext(entry.Name()) != ".md" {
			continue
		}

		markdown, err := os.ReadFile(filepath.Join(outputDir, entry.Name()))
		if err != nil {
			t.Fatal(err)
		}

		if len(strings.TrimSpace(string(markdown))) == 0 {
			t.Fatal("Markdown report is empty")
		}
	}
}
