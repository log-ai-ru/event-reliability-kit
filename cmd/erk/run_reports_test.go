package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sync"
	"testing"

	"github.com/log-ai-ru/event-reliability-kit/internal/model"
	"github.com/log-ai-ru/event-reliability-kit/internal/report"
)

func TestWriteReportAtomicallyDoesNotOverwriteExistingFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "report.json")
	original := []byte("original report")
	replacement := []byte("replacement report")

	if err := os.WriteFile(path, original, 0600); err != nil {
		t.Fatal(err)
	}

	err := writeReportAtomically(path, replacement)
	if !os.IsExist(err) {
		t.Fatalf("writeReportAtomically() error = %v, want existing-file error", err)
	}

	got, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != string(original) {
		t.Fatalf("existing report changed: got %q, want %q", got, original)
	}
}

func TestWriteReportAtomicallyConcurrentPublication(t *testing.T) {
	const writers = 16

	dir := t.TempDir()
	path := filepath.Join(dir, "report.json")

	var wg sync.WaitGroup
	var mu sync.Mutex
	successes := 0
	var unexpected []error
	payloads := make([][]byte, writers)

	for i := 0; i < writers; i++ {
		payloads[i] = []byte{byte(i), byte(i + 1)}
	}

	for i := 0; i < writers; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()

			err := writeReportAtomically(path, payloads[i])

			mu.Lock()
			defer mu.Unlock()

			if err == nil {
				successes++
			} else if !os.IsExist(err) {
				unexpected = append(unexpected, err)
			}
		}(i)
	}

	wg.Wait()

	if len(unexpected) != 0 {
		t.Fatalf("unexpected publication errors: %v", unexpected)
	}
	if successes != 1 {
		t.Fatalf("successful publications = %d, want 1", successes)
	}

	got, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}

	matched := false
	for _, payload := range payloads {
		if string(got) == string(payload) {
			matched = true
			break
		}
	}
	if !matched {
		t.Fatalf("published content %v does not match any writer", got)
	}
}

func TestPublishRunReportsStatuses(t *testing.T) {
	document := report.Document{
		Version:  "1.0.0",
		RunID:    model.RunID("publish-status-test"),
		Status:   model.ExperimentPass,
		Evidence: json.RawMessage(`{}`),
	}

	tests := []struct {
		name      string
		existing  []string
		want      artifactStatus
		wantFiles int
	}{
		{name: "written", want: artifactsWritten, wantFiles: 2},
		{name: "partial", existing: []string{"json"}, want: artifactsPartial, wantFiles: 2},
		{name: "failed", existing: []string{"json", "md"}, want: artifactsFailed, wantFiles: 2},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()

			for _, ext := range tt.existing {
				path := filepath.Join(dir, string(document.RunID)+"."+ext)
				if err := os.WriteFile(path, []byte("original"), 0600); err != nil {
					t.Fatal(err)
				}
			}

			got := publishRunReports(document, dir, "json,markdown", 1<<20)
			if got != tt.want {
				t.Fatalf("publishRunReports() = %s, want %s", got, tt.want)
			}

			entries, err := os.ReadDir(dir)
			if err != nil {
				t.Fatal(err)
			}
			if len(entries) != tt.wantFiles {
				t.Fatalf("files = %d, want %d", len(entries), tt.wantFiles)
			}

			for _, ext := range tt.existing {
				path := filepath.Join(dir, string(document.RunID)+"."+ext)
				data, err := os.ReadFile(path)
				if err != nil {
					t.Fatal(err)
				}
				if string(data) != "original" {
					t.Fatalf("existing %s report was overwritten", ext)
				}
			}
		})
	}
}
