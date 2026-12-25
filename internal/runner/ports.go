package runner

import (
	"context"

	"github.com/log-ai-ru/event-reliability-kit/internal/evaluator"
	"github.com/log-ai-ru/event-reliability-kit/internal/evidence"
	"github.com/log-ai-ru/event-reliability-kit/internal/model"
)

type DeliveryPort interface {
	Deliver(
		ctx context.Context,
		command model.DeliveryCommand,
	) (model.DeliveryResult, error)
}

type ObservationPort interface {
	Observe(
		ctx context.Context,
		request model.ObservationRequest,
	) (model.Observation, error)
}

type InvariantEvaluator interface {
	Evaluate(
		definitions []model.InvariantDefinition,
		observations evaluator.ObservationSet,
	) ([]model.InvariantResult, error)
}

type EvidenceCollector interface {
	Append(command evidence.AppendCommand) (evidence.EvidenceEvent, error)
	Finalize(request evidence.FinalizationRequest) (evidence.Snapshot, error)
}
