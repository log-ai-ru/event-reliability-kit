package evidence

import (
	"errors"

	"github.com/log-ai-ru/event-reliability-kit/internal/model"
)

type DeliverySkippedPayload struct {
	attemptNumber uint64
	scenarioStep  uint64
	skipReason    string
}

func NewDeliverySkippedPayload(
	attemptNumber uint64,
	scenarioStep uint64,
	skipReason string,
) (DeliverySkippedPayload, error) {
	if attemptNumber == 0 || scenarioStep == 0 || !validReasonCode(skipReason) {
		return DeliverySkippedPayload{}, errors.New("invalid delivery skipped payload")
	}
	return DeliverySkippedPayload{
		attemptNumber: attemptNumber,
		scenarioStep:  scenarioStep,
		skipReason:    skipReason,
	}, nil
}

func (p DeliverySkippedPayload) AttemptNumber() uint64 { return p.attemptNumber }
func (p DeliverySkippedPayload) ScenarioStep() uint64  { return p.scenarioStep }
func (p DeliverySkippedPayload) SkipReason() string    { return p.skipReason }
func (DeliverySkippedPayload) eventType() EventType    { return EventDeliverySkipped }

type DeliveryStartedPayload struct {
	attemptNumber             uint64
	scenarioStep              uint64
	runnerDispatchedElapsedNS uint64
}

func NewDeliveryStartedPayload(
	attemptNumber uint64,
	scenarioStep uint64,
	runnerDispatchedElapsedNS uint64,
) (DeliveryStartedPayload, error) {
	if attemptNumber == 0 || scenarioStep == 0 {
		return DeliveryStartedPayload{}, errors.New("invalid delivery started identity")
	}
	return DeliveryStartedPayload{
		attemptNumber:             attemptNumber,
		scenarioStep:              scenarioStep,
		runnerDispatchedElapsedNS: runnerDispatchedElapsedNS,
	}, nil
}

func (p DeliveryStartedPayload) AttemptNumber() uint64 { return p.attemptNumber }
func (p DeliveryStartedPayload) ScenarioStep() uint64  { return p.scenarioStep }
func (p DeliveryStartedPayload) RunnerDispatchedElapsedNS() uint64 {
	return p.runnerDispatchedElapsedNS
}
func (DeliveryStartedPayload) eventType() EventType { return EventDeliveryStarted }

type DeliveryCompletedPayload struct {
	transportOutcome      model.TransportOutcome
	adapterElapsedStartNS *uint64
	adapterElapsedEndNS   *uint64
	durationNS            *uint64
	httpStatus            *int
	responseMetadata      model.ResponseMetadata
	errorCategory         *model.ErrorCategory
}

func NewDeliveryCompletedPayload(
	transportOutcome model.TransportOutcome,
	adapterElapsedStartNS *uint64,
	adapterElapsedEndNS *uint64,
	durationNS *uint64,
	httpStatus *int,
	responseMetadata model.ResponseMetadata,
	errorCategory *model.ErrorCategory,
) (DeliveryCompletedPayload, error) {
	if !validTransportOutcome(transportOutcome) {
		return DeliveryCompletedPayload{}, errors.New("invalid transport outcome")
	}
	if transportOutcome == model.TransportResponseReceived {
		if httpStatus == nil || *httpStatus < 100 || *httpStatus > 599 {
			return DeliveryCompletedPayload{}, errors.New("received response requires valid HTTP status")
		}
	} else if httpStatus != nil {
		return DeliveryCompletedPayload{}, errors.New("HTTP status requires received response")
	}
	if transportOutcome == model.TransportOutcomeUnknown && httpStatus != nil {
		return DeliveryCompletedPayload{}, errors.New("unknown outcome cannot contain HTTP status")
	}
	if (adapterElapsedStartNS == nil) != (adapterElapsedEndNS == nil) {
		return DeliveryCompletedPayload{}, errors.New("adapter timing endpoints must be supplied together")
	}
	if adapterElapsedStartNS != nil {
		if *adapterElapsedEndNS < *adapterElapsedStartNS {
			return DeliveryCompletedPayload{}, errors.New("adapter end precedes start")
		}
		if durationNS == nil || *durationNS != *adapterElapsedEndNS-*adapterElapsedStartNS {
			return DeliveryCompletedPayload{}, errors.New("adapter duration does not match timing endpoints")
		}
	} else if durationNS != nil {
		return DeliveryCompletedPayload{}, errors.New("duration requires adapter timing endpoints")
	}
	if errorCategory != nil && !errorCategory.IsValid() {
		return DeliveryCompletedPayload{}, errors.New("invalid error category")
	}

	p := DeliveryCompletedPayload{
		transportOutcome: transportOutcome,
		responseMetadata: responseMetadata,
	}
	p.adapterElapsedStartNS = cloneUint64(adapterElapsedStartNS)
	p.adapterElapsedEndNS = cloneUint64(adapterElapsedEndNS)
	p.durationNS = cloneUint64(durationNS)
	p.httpStatus = cloneInt(httpStatus)
	p.errorCategory = cloneErrorCategory(errorCategory)
	return p, nil
}

func (p DeliveryCompletedPayload) TransportOutcome() model.TransportOutcome {
	return p.transportOutcome
}
func (p DeliveryCompletedPayload) AdapterElapsedStartNS() (uint64, bool) {
	return readUint64(p.adapterElapsedStartNS)
}
func (p DeliveryCompletedPayload) AdapterElapsedEndNS() (uint64, bool) {
	return readUint64(p.adapterElapsedEndNS)
}
func (p DeliveryCompletedPayload) DurationNS() (uint64, bool) {
	return readUint64(p.durationNS)
}
func (p DeliveryCompletedPayload) HTTPStatus() (int, bool) {
	if p.httpStatus == nil {
		return 0, false
	}
	return *p.httpStatus, true
}
func (p DeliveryCompletedPayload) ResponseMetadata() model.ResponseMetadata {
	return p.responseMetadata
}
func (p DeliveryCompletedPayload) ErrorCategory() (model.ErrorCategory, bool) {
	if p.errorCategory == nil {
		return "", false
	}
	return *p.errorCategory, true
}
func (DeliveryCompletedPayload) eventType() EventType { return EventDeliveryCompleted }

type DeliveryInterruptedPayload struct {
	attemptNumber         uint64
	interruptionReason    string
	transportOutcome      model.TransportOutcome
	adapterElapsedStartNS *uint64
	adapterElapsedEndNS   *uint64
}

func NewDeliveryInterruptedPayload(
	attemptNumber uint64,
	interruptionReason string,
	transportOutcome model.TransportOutcome,
	adapterElapsedStartNS *uint64,
	adapterElapsedEndNS *uint64,
) (DeliveryInterruptedPayload, error) {
	if attemptNumber == 0 || !validReasonCode(interruptionReason) {
		return DeliveryInterruptedPayload{}, errors.New("invalid delivery interruption identity or reason")
	}
	if !validTransportOutcome(transportOutcome) {
		return DeliveryInterruptedPayload{}, errors.New("invalid transport outcome")
	}
	if (adapterElapsedStartNS == nil) != (adapterElapsedEndNS == nil) {
		return DeliveryInterruptedPayload{}, errors.New("adapter timing endpoints must be supplied together")
	}
	if adapterElapsedStartNS != nil && *adapterElapsedEndNS < *adapterElapsedStartNS {
		return DeliveryInterruptedPayload{}, errors.New("adapter end precedes start")
	}

	return DeliveryInterruptedPayload{
		attemptNumber:         attemptNumber,
		interruptionReason:    interruptionReason,
		transportOutcome:      transportOutcome,
		adapterElapsedStartNS: cloneUint64(adapterElapsedStartNS),
		adapterElapsedEndNS:   cloneUint64(adapterElapsedEndNS),
	}, nil
}

func (p DeliveryInterruptedPayload) AttemptNumber() uint64 { return p.attemptNumber }
func (p DeliveryInterruptedPayload) InterruptionReason() string {
	return p.interruptionReason
}
func (p DeliveryInterruptedPayload) TransportOutcome() model.TransportOutcome {
	return p.transportOutcome
}
func (p DeliveryInterruptedPayload) AdapterElapsedStartNS() (uint64, bool) {
	return readUint64(p.adapterElapsedStartNS)
}
func (p DeliveryInterruptedPayload) AdapterElapsedEndNS() (uint64, bool) {
	return readUint64(p.adapterElapsedEndNS)
}
func (DeliveryInterruptedPayload) eventType() EventType {
	return EventDeliveryInterrupted
}

func validReasonCode(value string) bool {
	if len(value) == 0 || len(value) > 64 {
		return false
	}
	for _, r := range value {
		if !(r >= 'A' && r <= 'Z') &&
			!(r >= '0' && r <= '9') &&
			r != '_' {
			return false
		}
	}
	return true
}

func validTransportOutcome(value model.TransportOutcome) bool {
	switch value {
	case model.TransportNotSent,
		model.TransportResponseReceived,
		model.TransportOutcomeUnknown:
		return true
	default:
		return false
	}
}

func cloneUint64(value *uint64) *uint64 {
	if value == nil {
		return nil
	}
	copy := *value
	return &copy
}

func cloneInt(value *int) *int {
	if value == nil {
		return nil
	}
	copy := *value
	return &copy
}

func cloneErrorCategory(value *model.ErrorCategory) *model.ErrorCategory {
	if value == nil {
		return nil
	}
	copy := *value
	return &copy
}

func readUint64(value *uint64) (uint64, bool) {
	if value == nil {
		return 0, false
	}
	return *value, true
}
