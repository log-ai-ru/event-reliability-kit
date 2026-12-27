package runner

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"time"

	"github.com/log-ai-ru/event-reliability-kit/internal/evidence"
	"github.com/log-ai-ru/event-reliability-kit/internal/model"
)

func newDeliveryID() (model.DeliveryID, error) {
	var raw [16]byte
	if _, err := rand.Read(raw[:]); err != nil {
		return "", err
	}
	return model.DeliveryID(hex.EncodeToString(raw[:])), nil
}

func (r *Runner) executePlannedSteps(
	ctx context.Context,
	runOrigin time.Time,
	scenarioID model.ScenarioID,
	plan evidence.ScenarioPlanEvidence,
	maxConcurrentRequests uint64,
) (deliveryStats, error) {
	if len(plan.ConcurrencyGroups()) > 0 {
		return r.executeConcurrentSteps(ctx, runOrigin, scenarioID, plan, maxConcurrentRequests)
	}

	steps := plan.Steps()
	stats := newDeliveryStats(uint64(len(steps)))

	events := make(map[model.EventID]model.LogicalEvent)
	for _, planned := range plan.Events() {
		event, err := model.NewLogicalEvent(
			planned.EventID(),
			planned.Version(),
			planned.Payload(),
		)
		if err != nil {
			return stats, err
		}
		events[planned.EventID()] = event
	}

	attempts := make(map[model.EventID]uint64)

	for index, step := range steps {
		if err := ctx.Err(); err != nil {
			stats.unmaterialized = 0
			for range steps[index:] {
				stats.unmaterialized++
			}
			return stats, nil
		}

		event, exists := events[step.EventID()]
		if !exists {
			return stats, errors.New("planned step references unknown event")
		}

		attempts[step.EventID()]++
		attemptNumber := attempts[step.EventID()]

		deliveryID, err := newDeliveryID()
		if err != nil {
			return stats, err
		}

		attempt, err := model.NewDeliveryAttempt(
			deliveryID, step.EventID(), attemptNumber,
		)
		if err != nil {
			return stats, err
		}

		command, err := model.NewDeliveryCommand(event, attempt, step.TargetID())
		if err != nil {
			return stats, err
		}

		eventID := step.EventID()
		deliveryContext, err := evidence.NewEnvelopeContext(
			&scenarioID, nil, &eventID, &deliveryID,
		)
		if err != nil {
			return stats, err
		}

		startElapsed := time.Since(runOrigin)
		if startElapsed < 0 {
			return stats, errors.New("negative runner elapsed time")
		}

		startedPayload, err := evidence.NewDeliveryStartedPayload(
			attemptNumber,
			step.ScenarioStep(),
			uint64(startElapsed),
		)
		if err != nil {
			return stats, err
		}

		startedCommand, err := evidence.NewAppendCommand(deliveryContext, startedPayload)
		if err != nil {
			return stats, err
		}
		if _, err := r.evidence.Append(startedCommand); err != nil {
			return stats, err
		}

		stats.materialized++
		stats.started++

		result, deliveryErr := r.delivery.Deliver(ctx, command)

		if ctx.Err() != nil {
			var startNS, endNS *uint64

			if startedAt, ok := result.StartedAt(); ok {
				elapsed := startedAt.Sub(runOrigin)
				if elapsed >= 0 {
					value := uint64(elapsed)
					startNS = &value
				}
			}
			if completedAt, ok := result.CompletedAt(); ok {
				elapsed := completedAt.Sub(runOrigin)
				if elapsed >= 0 {
					value := uint64(elapsed)
					endNS = &value
				}
			}

			reason := "CONTEXT_CANCELLED"
			if errors.Is(ctx.Err(), context.DeadlineExceeded) {
				reason = "DEADLINE_EXCEEDED"
			}

			outcome := result.Outcome()
			if outcome == "" {
				outcome = model.TransportOutcomeUnknown
			}

			payload, err := evidence.NewDeliveryInterruptedPayload(
				attemptNumber, reason, outcome, startNS, endNS,
			)
			if err != nil {
				return stats, err
			}
			appendCommand, err := evidence.NewAppendCommand(deliveryContext, payload)
			if err != nil {
				return stats, err
			}
			if _, err := r.evidence.Append(appendCommand); err != nil {
				return stats, err
			}

			stats.interrupted++
			stats.unmaterialized = 0
			for range steps[index+1:] {
				stats.unmaterialized++
			}
			stats.failed = true
			return stats, nil
		}

		var startNS, endNS, durationNS *uint64

		if startedAt, ok := result.StartedAt(); ok {
			elapsed := startedAt.Sub(runOrigin)
			if elapsed < 0 {
				return stats, errors.New("adapter start precedes run origin")
			}
			value := uint64(elapsed)
			startNS = &value
		}

		if completedAt, ok := result.CompletedAt(); ok {
			elapsed := completedAt.Sub(runOrigin)
			if elapsed < 0 {
				return stats, errors.New("adapter completion precedes run origin")
			}
			value := uint64(elapsed)
			endNS = &value
		}

		if startNS != nil && endNS != nil {
			if *endNS < *startNS {
				return stats, errors.New("adapter interval has negative duration")
			}
			duration := *endNS - *startNS
			durationNS = &duration
			stats.intervals[step.ScenarioStep()] = evidence.OverlapInterval{
				Start: *startNS,
				End:   *endNS,
			}
		}

		var status *int
		if value, ok := result.HTTPStatus(); ok {
			status = &value
		}

		var category *model.ErrorCategory
		if value, ok := result.ErrorCategory(); ok {
			category = &value
		}

		payload, err := evidence.NewDeliveryCompletedPayload(
			result.Outcome(),
			startNS,
			endNS,
			durationNS,
			status,
			result.ResponseMetadata(),
			category,
		)
		if err != nil {
			return stats, err
		}

		appendCommand, err := evidence.NewAppendCommand(deliveryContext, payload)
		if err != nil {
			return stats, err
		}
		if _, err := r.evidence.Append(appendCommand); err != nil {
			return stats, err
		}

		stats.completed++

		if deliveryErr != nil || category != nil ||
			result.Outcome() != model.TransportResponseReceived {
			stats.failed = true
		}
	}

	return stats, nil
}
