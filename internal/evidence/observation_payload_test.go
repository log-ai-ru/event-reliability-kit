package evidence

import (
	"testing"

	"github.com/log-ai-ru/event-reliability-kit/internal/model"
)

func TestObservationRecordedPayloadAllowsZeroElapsed(t *testing.T) {
	state := model.NewJSONNull()
	payload, err := NewObservationRecordedPayload(
		model.ObservationInitial,
		model.ObservationAcquired,
		nil,
		&state,
		nil,
		0,
		"",
	)
	if err != nil {
		t.Fatalf("zero elapsed must be accepted: %v", err)
	}
	if payload.ObservationCompletedElapsedNS() != 0 {
		t.Fatal("unexpected observation completion elapsed time")
	}
}
