package model

import (
	"testing"
	"time"
)

func TestNewObservationRequest(t *testing.T) {
	request, err := NewObservationRequest(
		RunID("run-1"),
		SuiteID("suite-1"),
		TargetID("target-1"),
		ObservationInitial,
		2*time.Second,
		4096,
	)
	if err != nil {
		t.Fatal(err)
	}

	if request.RunID() != RunID("run-1") {
		t.Fatal("unexpected run ID")
	}
	if request.SuiteID() != SuiteID("suite-1") {
		t.Fatal("unexpected suite ID")
	}
	if request.TargetID() != TargetID("target-1") {
		t.Fatal("unexpected target ID")
	}
	if request.Phase() != ObservationInitial {
		t.Fatal("unexpected phase")
	}
	if request.Timeout() != 2*time.Second {
		t.Fatal("unexpected timeout")
	}
	if request.MaxBytes() != 4096 {
		t.Fatal("unexpected maximum size")
	}
}

func TestNewObservationRequestRejectsInvalidValues(t *testing.T) {
	tests := []struct {
		name    string
		runID   RunID
		suiteID SuiteID
		target  TargetID
		phase   ObservationPhase
		timeout time.Duration
		max     uint64
	}{
		{"missing run ID", "", "suite", "target", ObservationInitial, time.Second, 100},
		{"missing suite ID", "run", "", "target", ObservationInitial, time.Second, 100},
		{"missing target ID", "run", "suite", "", ObservationInitial, time.Second, 100},
		{"invalid phase", "run", "suite", "target", "INVALID", time.Second, 100},
		{"zero timeout", "run", "suite", "target", ObservationInitial, 0, 100},
		{"negative timeout", "run", "suite", "target", ObservationInitial, -time.Second, 100},
		{"zero size", "run", "suite", "target", ObservationInitial, time.Second, 0},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			_, err := NewObservationRequest(
				test.runID,
				test.suiteID,
				test.target,
				test.phase,
				test.timeout,
				test.max,
			)
			if err == nil {
				t.Fatal("expected validation error")
			}
		})
	}
}

func TestNewAcquiredObservation(t *testing.T) {
	now := time.Date(2026, 12, 24, 10, 0, 0, 0, time.UTC)
	state, err := ParseJSONValue([]byte(`{"count":3}`), 1024)
	if err != nil {
		t.Fatal(err)
	}

	observation, err := NewAcquiredObservation(
		TargetID("target-1"),
		OracleID("oracle-1"),
		state,
		now,
	)
	if err != nil {
		t.Fatal(err)
	}

	if observation.TargetID() != TargetID("target-1") {
		t.Fatal("unexpected target ID")
	}
	if oracleID, ok := observation.OracleID(); !ok || oracleID != OracleID("oracle-1") {
		t.Fatal("unexpected oracle ID")
	}
	if observation.Status() != ObservationAcquired {
		t.Fatal("unexpected acquisition status")
	}
	if _, ok := observation.ErrorCategory(); ok {
		t.Fatal("acquired observation must not have an error category")
	}
	if !observation.ObservedAt().Equal(now) {
		t.Fatal("unexpected observation time")
	}

	actual, ok := observation.State()
	if !ok {
		t.Fatal("acquired observation must expose state")
	}
	if actual.Kind() != JSONKindObject {
		t.Fatal("unexpected state kind")
	}
}

func TestAcquiredObservationAllowsExplicitNull(t *testing.T) {
	now := time.Now()
	observation, err := NewAcquiredObservation(
		TargetID("target-1"),
		OracleID("oracle-1"),
		NewJSONNull(),
		now,
	)
	if err != nil {
		t.Fatal(err)
	}

	state, ok := observation.State()
	if !ok || !state.IsNull() {
		t.Fatal("explicit JSON null must be a valid acquired state")
	}
}

func TestNewAcquiredObservationRejectsInvalidValues(t *testing.T) {
	now := time.Now()

	tests := []struct {
		name   string
		target TargetID
		state  JSONValue
		time   time.Time
	}{
		{"missing target", "", NewJSONNull(), now},
		{"invalid state", "target-1", JSONValue{}, now},
		{"missing time", "target-1", NewJSONNull(), time.Time{}},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			_, err := NewAcquiredObservation(
				test.target,
				OracleID("oracle-1"),
				test.state,
				test.time,
			)
			if err == nil {
				t.Fatal("expected validation error")
			}
		})
	}
}

func TestNewFailedObservation(t *testing.T) {
	now := time.Now()
	observation, err := NewFailedObservation(
		TargetID("target-1"),
		OracleID("oracle-1"),
		ErrorOracleUnavailable,
		now,
	)
	if err != nil {
		t.Fatal(err)
	}

	if observation.Status() != ObservationFailed {
		t.Fatal("unexpected acquisition status")
	}
	if _, ok := observation.State(); ok {
		t.Fatal("failed observation must not contain state")
	}
	if category, ok := observation.ErrorCategory(); !ok || category != ErrorOracleUnavailable {
		t.Fatal("failed observation must contain its error category")
	}
	if !observation.ObservedAt().Equal(now) {
		t.Fatal("unexpected observation time")
	}
}

func TestNewFailedObservationRejectsInvalidValues(t *testing.T) {
	now := time.Now()

	tests := []struct {
		name     string
		target   TargetID
		category ErrorCategory
		time     time.Time
	}{
		{"missing target", "", ErrorOracleUnavailable, now},
		{"invalid category", "target-1", ErrorCategory("RAW_ERROR"), now},
		{"missing time", "target-1", ErrorOracleUnavailable, time.Time{}},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			_, err := NewFailedObservation(
				test.target,
				OracleID("oracle-1"),
				test.category,
				test.time,
			)
			if err == nil {
				t.Fatal("expected validation error")
			}
		})
	}
}

func TestObservationZeroValueDoesNotExposeStateOrError(t *testing.T) {
	var observation Observation

	if _, ok := observation.State(); ok {
		t.Fatal("zero-value observation must not expose state")
	}
	if _, ok := observation.ErrorCategory(); ok {
		t.Fatal("zero-value observation must not expose error category")
	}
	if _, ok := observation.OracleID(); ok {
		t.Fatal("zero-value observation must not expose oracle ID")
	}
}
