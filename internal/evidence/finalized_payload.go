package evidence

import (
	"errors"

	"github.com/log-ai-ru/event-reliability-kit/internal/model"
)

type RunFinalizedPayload struct {
	experimentStatus model.ExperimentStatus
	evidenceComplete bool
	eventCount       uint64
	summary          RunSummary
}

func newRunFinalizedPayload(
	status model.ExperimentStatus,
	eventCount uint64,
	summary RunSummary,
) (RunFinalizedPayload, error) {
	if status != model.ExperimentPass &&
		status != model.ExperimentFail &&
		status != model.ExperimentError {
		return RunFinalizedPayload{}, errors.New("invalid experiment status")
	}
	if eventCount == 0 {
		return RunFinalizedPayload{}, errors.New("event count must be positive")
	}

	return RunFinalizedPayload{
		experimentStatus: status,
		evidenceComplete: true,
		eventCount:       eventCount,
		summary:          summary,
	}, nil
}

func (p RunFinalizedPayload) ExperimentStatus() model.ExperimentStatus {
	return p.experimentStatus
}

func (p RunFinalizedPayload) EvidenceComplete() bool {
	return p.evidenceComplete
}

func (p RunFinalizedPayload) EventCount() uint64 {
	return p.eventCount
}

func (p RunFinalizedPayload) Summary() RunSummary {
	return p.summary
}

func (RunFinalizedPayload) eventType() EventType {
	return EventRunFinalized
}
