package evidence

import "errors"

const FaultPointAfterCommitBeforeACK = "AFTER_COMMIT_BEFORE_ACK"

type FaultInjectionRecordedPayload struct {
	faultPoint                string
	triggered                 bool
	commitConfirmed           bool
	acknowledgementSuppressed bool
}

func NewFaultInjectionRecordedPayload() (FaultInjectionRecordedPayload, error) {
	payload := FaultInjectionRecordedPayload{
		faultPoint:                FaultPointAfterCommitBeforeACK,
		triggered:                 true,
		commitConfirmed:           true,
		acknowledgementSuppressed: true,
	}

	if !payload.IsValid() {
		return FaultInjectionRecordedPayload{}, errors.New("invalid fault injection payload")
	}

	return payload, nil
}

func (p FaultInjectionRecordedPayload) IsValid() bool {
	return p.faultPoint == FaultPointAfterCommitBeforeACK &&
		p.triggered &&
		p.commitConfirmed &&
		p.acknowledgementSuppressed
}

func (p FaultInjectionRecordedPayload) FaultPoint() string {
	return p.faultPoint
}

func (p FaultInjectionRecordedPayload) Triggered() bool {
	return p.triggered
}

func (p FaultInjectionRecordedPayload) CommitConfirmed() bool {
	return p.commitConfirmed
}

func (p FaultInjectionRecordedPayload) AcknowledgementSuppressed() bool {
	return p.acknowledgementSuppressed
}

func (FaultInjectionRecordedPayload) eventType() EventType {
	return EventFaultInjectionRecorded
}
