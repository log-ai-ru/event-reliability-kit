package evaluator

import (
	"github.com/log-ai-ru/event-reliability-kit/internal/model"
)

// ObservationSet contains the observations available to one evaluation.
type ObservationSet struct {
	Initial map[model.TargetID]model.Observation
	Final   map[model.TargetID]model.Observation
}

// Evaluator evaluates invariant definitions against acquired observations.
type Evaluator interface {
	Evaluate(
		definitions []model.InvariantDefinition,
		observations ObservationSet,
	) ([]model.InvariantResult, error)
}
