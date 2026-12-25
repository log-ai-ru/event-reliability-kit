package model

import (
	"testing"
	"time"
)

func TestErrorCategoryValidity(t *testing.T) {
	valid := []ErrorCategory{
		ErrorConfigInvalid,
		ErrorPolicyDenied,
		ErrorTransport,
		ErrorOracleUnavailable,
		ErrorObservationInvalid,
		ErrorScenario,
		ErrorEvaluation,
		ErrorReportEncoding,
		ErrorArtifactOutput,
		ErrorCancelled,
	}

	for _, category := range valid {
		if !category.IsValid() {
			t.Errorf("expected %q to be valid", category)
		}
	}

	if ErrorCategory("INTERNAL_ERROR").IsValid() {
		t.Fatal("unknown category must be invalid")
	}
}

func TestHeaderValueValidation(t *testing.T) {
	header, err := NewHeaderValue("Content-Type", "application/json")
	if err != nil {
		t.Fatal(err)
	}
	if header.Name() != "content-type" {
		t.Fatalf("unexpected normalized name: %q", header.Name())
	}
	if header.Value() != "application/json" {
		t.Fatalf("unexpected value: %q", header.Value())
	}

	invalid := []struct {
		name  string
		value string
	}{
		{"", "value"},
		{"bad name", "value"},
		{"content-type", "bad\r\nvalue"},
	}

	for _, input := range invalid {
		if _, err := NewHeaderValue(input.name, input.value); err == nil {
			t.Errorf("expected invalid header %q to be rejected", input.name)
		}
	}
}

func TestResponseMetadataValidationAndCopy(t *testing.T) {
	header, err := NewHeaderValue("Content-Type", "application/json")
	if err != nil {
		t.Fatal(err)
	}

	headers := []HeaderValue{header}
	metadata, err := NewResponseMetadata(headers, 42, "sha256:abc")
	if err != nil {
		t.Fatal(err)
	}

	headers[0] = HeaderValue{name: "x-secret", value: "secret"}

	got := metadata.Headers()
	if len(got) != 1 || got[0].Name() != "content-type" {
		t.Fatal("metadata retained caller-owned header slice")
	}

	got[0] = HeaderValue{name: "x-mutated", value: "mutated"}
	if metadata.Headers()[0].Name() != "content-type" {
		t.Fatal("Headers exposed internal slice")
	}

	if metadata.BytesReceived() != 42 {
		t.Fatalf("unexpected bytes received: %d", metadata.BytesReceived())
	}
	if metadata.BodyDigest() != "sha256:abc" {
		t.Fatalf("unexpected digest: %q", metadata.BodyDigest())
	}

	unsafeHeader, err := NewHeaderValue("X-Secret", "secret")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := NewResponseMetadata([]HeaderValue{unsafeHeader}, 1, ""); err == nil {
		t.Fatal("non-allowlisted header must be rejected")
	}
}

func TestNewDeliveryResultValidCases(t *testing.T) {
	start := time.Date(2026, 12, 24, 10, 0, 0, 0, time.UTC)
	end := start.Add(time.Second)
	status := 200

	header, err := NewHeaderValue("Content-Type", "application/json")
	if err != nil {
		t.Fatal(err)
	}
	metadata, err := NewResponseMetadata([]HeaderValue{header}, 12, "sha256:abc")
	if err != nil {
		t.Fatal(err)
	}

	result, err := NewDeliveryResult(
		TransportResponseReceived,
		&start,
		&end,
		&status,
		metadata,
		ErrorTransport,
	)
	if err != nil {
		t.Fatal(err)
	}

	if result.Outcome() != TransportResponseReceived {
		t.Fatal("unexpected transport outcome")
	}
	if got, ok := result.HTTPStatus(); !ok || got != 200 {
		t.Fatalf("unexpected HTTP status: %d, %v", got, ok)
	}
	if got, ok := result.ErrorCategory(); !ok || got != ErrorTransport {
		t.Fatalf("unexpected error category: %q, %v", got, ok)
	}
	if got, ok := result.StartedAt(); !ok || !got.Equal(start) {
		t.Fatal("unexpected start time")
	}
	if got, ok := result.CompletedAt(); !ok || !got.Equal(end) {
		t.Fatal("unexpected completion time")
	}

	notSent, err := NewDeliveryResult(
		TransportNotSent, nil, nil, nil, ResponseMetadata{}, "",
	)
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := notSent.StartedAt(); ok {
		t.Fatal("absent start time must remain absent")
	}
	if _, ok := notSent.ErrorCategory(); ok {
		t.Fatal("absent error category must remain absent")
	}

	unknown, err := NewDeliveryResult(
		TransportOutcomeUnknown, &start, nil, nil, ResponseMetadata{}, ErrorTransport,
	)
	if err != nil {
		t.Fatal(err)
	}
	if unknown.Outcome() != TransportOutcomeUnknown {
		t.Fatal("unexpected unknown outcome")
	}
}

func TestNewDeliveryResultRejectsInvalidCombinations(t *testing.T) {
	start := time.Date(2026, 12, 24, 10, 0, 0, 0, time.UTC)
	end := start.Add(-time.Second)
	status := 200
	badStatus := 99

	tests := []struct {
		name          string
		outcome       TransportOutcome
		startedAt     *time.Time
		completedAt   *time.Time
		httpStatus    *int
		metadata      ResponseMetadata
		errorCategory ErrorCategory
	}{
		{
			name:    "unknown outcome",
			outcome: TransportOutcome("INVALID"),
		},
		{
			name:       "invalid HTTP status",
			outcome:    TransportResponseReceived,
			httpStatus: &badStatus,
		},
		{
			name:       "status without response",
			outcome:    TransportNotSent,
			httpStatus: &status,
		},
		{
			name:    "response without status",
			outcome: TransportResponseReceived,
		},
		{
			name:        "completion before start",
			outcome:     TransportNotSent,
			startedAt:   &start,
			completedAt: &end,
		},
		{
			name:        "completion without start",
			outcome:     TransportNotSent,
			completedAt: &start,
		},
		{
			name:          "invalid error category",
			outcome:       TransportNotSent,
			errorCategory: ErrorCategory("RAW_INTERNAL_ERROR"),
		},
		{
			name:     "response metadata without response",
			outcome:  TransportNotSent,
			metadata: ResponseMetadata{bytesReceived: 1},
		},
		{
			name:       "unknown outcome with status",
			outcome:    TransportOutcomeUnknown,
			httpStatus: &status,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			_, err := NewDeliveryResult(
				test.outcome,
				test.startedAt,
				test.completedAt,
				test.httpStatus,
				test.metadata,
				test.errorCategory,
			)
			if err == nil {
				t.Fatal("expected validation error")
			}
		})
	}
}

func TestDeliveryResultCopiesPointerInputs(t *testing.T) {
	start := time.Date(2026, 12, 24, 10, 0, 0, 0, time.UTC)
	end := start.Add(time.Second)
	status := 200

	result, err := NewDeliveryResult(
		TransportResponseReceived,
		&start,
		&end,
		&status,
		ResponseMetadata{},
		"",
	)
	if err != nil {
		t.Fatal(err)
	}

	start = start.Add(time.Hour)
	end = end.Add(time.Hour)
	status = 500

	if got, _ := result.StartedAt(); !got.Equal(time.Date(2026, 12, 24, 10, 0, 0, 0, time.UTC)) {
		t.Fatal("constructor retained caller-owned start pointer")
	}
	if got, _ := result.CompletedAt(); !got.Equal(time.Date(2026, 12, 24, 10, 0, 1, 0, time.UTC)) {
		t.Fatal("constructor retained caller-owned completion pointer")
	}
	if got, _ := result.HTTPStatus(); got != 200 {
		t.Fatal("constructor retained caller-owned status pointer")
	}
}
