package config

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestLoadFile(t *testing.T) {
	dir := t.TempDir()

	tests := []struct {
		name    string
		content string
		options LoadOptions
		wantErr bool
	}{
		{"valid suite JSON", `{"suite_version":"1.0"}`, LoadOptions{}, false},
		{"empty file", "", LoadOptions{}, true},
		{"malformed JSON", `{"suite_version":`, LoadOptions{}, true},
		{"size limit", `{"suite_version":"1.0"}`, LoadOptions{MaxBytes: 4}, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			path := filepath.Join(dir, "suite.json")
			if err := os.WriteFile(path, []byte(tt.content), 0600); err != nil {
				t.Fatal(err)
			}

			_, err := LoadFile(path, tt.options)
			if (err != nil) != tt.wantErr {
				t.Fatalf("LoadFile() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestLoadFileMissingPath(t *testing.T) {
	_, err := LoadFile(filepath.Join(t.TempDir(), "missing.json"), LoadOptions{})
	if err == nil {
		t.Fatal("expected error for missing file")
	}
}

func TestLoadFileRejectsInvalidMaxBytes(t *testing.T) {
	path := filepath.Join(t.TempDir(), "suite.json")
	if err := os.WriteFile(path, []byte(`{}`), 0600); err != nil {
		t.Fatal(err)
	}

	_, err := LoadFile(path, LoadOptions{MaxBytes: -1})
	if err == nil {
		t.Fatal("expected error for negative maximum size")
	}
}

func TestDuplicateKeyErrorIsPreserved(t *testing.T) {
	path := filepath.Join(t.TempDir(), "suite.json")
	if err := os.WriteFile(path, []byte(`{"a":1,"a":2}`), 0600); err != nil {
		t.Fatal(err)
	}

	_, err := LoadFile(path, LoadOptions{})
	if !errors.Is(err, ErrDuplicateKey) {
		t.Fatalf("error = %v, want ErrDuplicateKey", err)
	}
}
