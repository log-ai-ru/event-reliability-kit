package main

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/log-ai-ru/event-reliability-kit/internal/report"
)

type artifactStatus string

const (
	artifactsWritten artifactStatus = "WRITTEN"
	artifactsPartial artifactStatus = "PARTIAL"
	artifactsFailed  artifactStatus = "FAILED"
)

func publishRunReports(
	document report.Document,
	outputDir string,
	format string,
	maxBytes uint64,
) artifactStatus {
	type artifact struct {
		extension string
		data      []byte
	}

	var requested []artifact

	if format == "json" || format == "json,markdown" {
		data, err := document.JSON()
		if err != nil {
			fmt.Fprintf(os.Stderr, "cannot encode JSON report: %v\n", err)
		} else {
			requested = append(requested, artifact{extension: "json", data: data})
		}
	}

	if format == "markdown" || format == "json,markdown" {
		data, err := document.Markdown()
		if err != nil {
			fmt.Fprintf(os.Stderr, "cannot encode Markdown report: %v\n", err)
		} else {
			requested = append(requested, artifact{extension: "md", data: data})
		}
	}

	expected := 0
	if format == "json" || format == "json,markdown" {
		expected++
	}
	if format == "markdown" || format == "json,markdown" {
		expected++
	}

	if len(requested) != expected {
		// Encoding failed for at least one requested artifact.
		if len(requested) == 0 {
			return artifactsFailed
		}
	}

	var totalBytes uint64
	for _, item := range requested {
		if uint64(len(item.data)) > maxBytes-totalBytes {
			fmt.Fprintln(os.Stderr, "report size limit exceeded")
			return artifactsFailed
		}
		totalBytes += uint64(len(item.data))
	}

	if err := os.MkdirAll(outputDir, 0700); err != nil {
		fmt.Fprintf(os.Stderr, "cannot create report directory: %v\n", err)
		return artifactsFailed
	}

	published := 0
	for _, item := range requested {
		name := filepath.Join(outputDir, string(document.RunID)+"."+item.extension)
		if err := writeReportAtomically(name, item.data); err != nil {
			fmt.Fprintf(os.Stderr, "cannot publish %s report: %v\n", item.extension, err)
			continue
		}
		published++
		fmt.Fprintf(os.Stderr, "report written: %s\n", name)
	}

	if published == expected {
		return artifactsWritten
	}
	if published > 0 {
		return artifactsPartial
	}
	return artifactsFailed
}

func writeReportAtomically(path string, data []byte) error {
	dir := filepath.Dir(path)

	file, err := os.CreateTemp(dir, ".erk-report-*")
	if err != nil {
		return err
	}

	tempPath := file.Name()
	defer os.Remove(tempPath)

	if err := file.Chmod(0600); err != nil {
		_ = file.Close()
		return err
	}

	if _, err := file.Write(data); err != nil {
		_ = file.Close()
		return err
	}

	if err := file.Sync(); err != nil {
		_ = file.Close()
		return err
	}

	if err := file.Close(); err != nil {
		return err
	}

	return os.Rename(tempPath, path)
}
