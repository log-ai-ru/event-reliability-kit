package report

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestDocumentJSON(t *testing.T) {
	document := Document{
		Version:        "1.0.0",
		RunID:          "test-run",
		EvidenceDigest: "sha256:test",
		Evidence:       json.RawMessage(`{"events":[]}`),
	}

	data, err := document.JSON()
	if err != nil {
		t.Fatalf("JSON() error: %v", err)
	}
	if !json.Valid(data) {
		t.Fatal("JSON() returned invalid JSON")
	}

	var decoded Document
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("cannot decode report: %v", err)
	}
	if decoded.RunID != document.RunID {
		t.Fatalf("run ID = %q, want %q", decoded.RunID, document.RunID)
	}
}

func TestDocumentMarkdownEscapesTableCells(t *testing.T) {
	document := Document{
		Version: "1.0.0",
		RunID:   "test-run",
		Invariants: []Invariant{
			{
				ID:         "invariant-1",
				Path:       "state|value",
				Diagnostic: "first line\nsecond line",
			},
		},
	}

	data, err := document.Markdown()
	if err != nil {
		t.Fatalf("Markdown() error: %v", err)
	}

	output := string(data)
	if !strings.Contains(output, `state\|value`) {
		t.Fatal("Markdown() did not escape table separator")
	}
	if strings.Contains(output, "first line\nsecond line") {
		t.Fatal("Markdown() left a newline inside a table cell")
	}
}
