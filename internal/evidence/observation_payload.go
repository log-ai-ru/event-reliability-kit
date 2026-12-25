package evidence

import (
	"errors"

	"github.com/log-ai-ru/event-reliability-kit/internal/model"
)

type ObservationRecordedPayload struct {
	phase                         model.ObservationPhase
	status                        model.ObservationAcquisitionStatus
	oracleID                      *model.OracleID
	safeState                     *model.JSONValue
	errorCategory                 *model.ErrorCategory
	observationCompletedElapsedNS uint64
	stateDigest                   string
}

func NewObservationRecordedPayload(
	phase model.ObservationPhase,
	status model.ObservationAcquisitionStatus,
	oracleID *model.OracleID,
	safeState *model.JSONValue,
	errorCategory *model.ErrorCategory,
	observationCompletedElapsedNS uint64,
	stateDigest string,
) (ObservationRecordedPayload, error) {
	if phase != model.ObservationInitial && phase != model.ObservationFinal {
		return ObservationRecordedPayload{}, errors.New("invalid observation phase")
	}
	if oracleID != nil && *oracleID == "" {
		return ObservationRecordedPayload{}, errors.New("oracle identifier must not be empty")
	}

	switch status {
	case model.ObservationAcquired:
		if safeState == nil || !safeState.IsValid() || errorCategory != nil {
			return ObservationRecordedPayload{}, errors.New("acquired observation requires valid safe state and no error category")
		}
	case model.ObservationFailed:
		if safeState != nil || errorCategory == nil || !errorCategory.IsValid() {
			return ObservationRecordedPayload{}, errors.New("failed observation requires an error category and no safe state")
		}
	default:
		return ObservationRecordedPayload{}, errors.New("invalid observation acquisition status")
	}

	if len(stateDigest) > 128 {
		return ObservationRecordedPayload{}, errors.New("state digest exceeds maximum length")
	}

	payload := ObservationRecordedPayload{
		phase:                         phase,
		status:                        status,
		observationCompletedElapsedNS: observationCompletedElapsedNS,
		stateDigest:                   stateDigest,
	}

	if oracleID != nil {
		value := *oracleID
		payload.oracleID = &value
	}
	if safeState != nil {
		value := *safeState
		payload.safeState = &value
	}
	if errorCategory != nil {
		value := *errorCategory
		payload.errorCategory = &value
	}

	return payload, nil
}

func (p ObservationRecordedPayload) Phase() model.ObservationPhase {
	return p.phase
}

func (p ObservationRecordedPayload) Status() model.ObservationAcquisitionStatus {
	return p.status
}

func (p ObservationRecordedPayload) OracleID() (model.OracleID, bool) {
	if p.oracleID == nil {
		return "", false
	}
	return *p.oracleID, true
}

func (p ObservationRecordedPayload) SafeState() (model.JSONValue, bool) {
	if p.safeState == nil {
		return model.JSONValue{}, false
	}
	return *p.safeState, true
}

func (p ObservationRecordedPayload) ErrorCategory() (model.ErrorCategory, bool) {
	if p.errorCategory == nil {
		return "", false
	}
	return *p.errorCategory, true
}

func (p ObservationRecordedPayload) ObservationCompletedElapsedNS() uint64 {
	return p.observationCompletedElapsedNS
}

func (p ObservationRecordedPayload) StateDigest() string {
	return p.stateDigest
}

func (ObservationRecordedPayload) eventType() EventType {
	return EventObservationRecorded
}
