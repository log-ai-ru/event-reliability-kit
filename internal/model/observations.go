package model

import (
	"errors"
	"time"
)

type RunID string
type SuiteID string
type OracleID string

type ObservationPhase string

const (
	ObservationInitial ObservationPhase = "INITIAL"
	ObservationFinal   ObservationPhase = "FINAL"
)

type ObservationAcquisitionStatus string

const (
	ObservationAcquired ObservationAcquisitionStatus = "ACQUIRED"
	ObservationFailed   ObservationAcquisitionStatus = "ACQUISITION_ERROR"
)

type ObservationRequest struct {
	runID    RunID
	suiteID  SuiteID
	targetID TargetID
	phase    ObservationPhase
	timeout  time.Duration
	maxBytes uint64
}

func NewObservationRequest(
	runID RunID,
	suiteID SuiteID,
	targetID TargetID,
	phase ObservationPhase,
	timeout time.Duration,
	maxBytes uint64,
) (ObservationRequest, error) {
	if runID == "" {
		return ObservationRequest{}, errors.New("run ID is required")
	}
	if suiteID == "" {
		return ObservationRequest{}, errors.New("suite ID is required")
	}
	if targetID == "" {
		return ObservationRequest{}, errors.New("target ID is required")
	}
	if phase != ObservationInitial && phase != ObservationFinal {
		return ObservationRequest{}, errors.New("invalid observation phase")
	}
	if timeout <= 0 {
		return ObservationRequest{}, errors.New("observation timeout must be positive")
	}
	if maxBytes == 0 {
		return ObservationRequest{}, errors.New("observation size limit must be positive")
	}

	return ObservationRequest{
		runID:    runID,
		suiteID:  suiteID,
		targetID: targetID,
		phase:    phase,
		timeout:  timeout,
		maxBytes: maxBytes,
	}, nil
}

func (r ObservationRequest) RunID() RunID {
	return r.runID
}

func (r ObservationRequest) SuiteID() SuiteID {
	return r.suiteID
}

func (r ObservationRequest) TargetID() TargetID {
	return r.targetID
}

func (r ObservationRequest) Phase() ObservationPhase {
	return r.phase
}

func (r ObservationRequest) Timeout() time.Duration {
	return r.timeout
}

func (r ObservationRequest) MaxBytes() uint64 {
	return r.maxBytes
}

type Observation struct {
	targetID      TargetID
	oracleID      OracleID
	status        ObservationAcquisitionStatus
	state         JSONValue
	errorCategory ErrorCategory
	observedAt    time.Time
}

func NewAcquiredObservation(
	targetID TargetID,
	oracleID OracleID,
	state JSONValue,
	observedAt time.Time,
) (Observation, error) {
	if targetID == "" {
		return Observation{}, errors.New("target ID is required")
	}
	if !state.IsValid() {
		return Observation{}, errors.New("acquired observation requires valid state")
	}
	if observedAt.IsZero() {
		return Observation{}, errors.New("observation time is required")
	}

	return Observation{
		targetID:   targetID,
		oracleID:   oracleID,
		status:     ObservationAcquired,
		state:      cloneJSONValue(state),
		observedAt: observedAt,
	}, nil
}

func NewFailedObservation(
	targetID TargetID,
	oracleID OracleID,
	category ErrorCategory,
	observedAt time.Time,
) (Observation, error) {
	if targetID == "" {
		return Observation{}, errors.New("target ID is required")
	}
	if !category.IsValid() {
		return Observation{}, errors.New("valid error category is required")
	}
	if observedAt.IsZero() {
		return Observation{}, errors.New("observation time is required")
	}

	return Observation{
		targetID:      targetID,
		oracleID:      oracleID,
		status:        ObservationFailed,
		errorCategory: category,
		observedAt:    observedAt,
	}, nil
}

func (o Observation) TargetID() TargetID {
	return o.targetID
}

func (o Observation) OracleID() (OracleID, bool) {
	if o.oracleID == "" {
		return "", false
	}
	return o.oracleID, true
}

func (o Observation) Status() ObservationAcquisitionStatus {
	return o.status
}

func (o Observation) State() (JSONValue, bool) {
	if o.status != ObservationAcquired || !o.state.IsValid() {
		return JSONValue{}, false
	}
	return cloneJSONValue(o.state), true
}

func (o Observation) ErrorCategory() (ErrorCategory, bool) {
	if o.status != ObservationFailed || !o.errorCategory.IsValid() {
		return "", false
	}
	return o.errorCategory, true
}

func (o Observation) ObservedAt() time.Time {
	return o.observedAt
}
