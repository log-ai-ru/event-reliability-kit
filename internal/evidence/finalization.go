package evidence

import (
	"errors"

	"github.com/log-ai-ru/event-reliability-kit/internal/model"
)

type FinalizationRequest struct {
	experimentStatus model.ExperimentStatus
}

func NewFinalizationRequest(status model.ExperimentStatus) (FinalizationRequest, error) {
	switch status {
	case model.ExperimentPass, model.ExperimentFail, model.ExperimentError:
		return FinalizationRequest{experimentStatus: status}, nil
	default:
		return FinalizationRequest{}, errors.New("invalid experiment status")
	}
}

func (r FinalizationRequest) ExperimentStatus() model.ExperimentStatus {
	return r.experimentStatus
}
