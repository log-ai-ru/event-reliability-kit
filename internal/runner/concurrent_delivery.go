package runner

import (
	"context"
	"errors"
	"time"

	"github.com/log-ai-ru/event-reliability-kit/internal/evidence"
	"github.com/log-ai-ru/event-reliability-kit/internal/model"
)

type concurrentDeliveryJob struct {
	step    evidence.PlannedStep
	command model.DeliveryCommand
	context evidence.EnvelopeContext
	attempt uint64
}

type concurrentDeliveryResult struct {
	job    concurrentDeliveryJob
	result model.DeliveryResult
	err    error
}

func (r *Runner) executeConcurrentSteps(
	ctx context.Context,
	runOrigin time.Time,
	scenarioID model.ScenarioID,
	plan evidence.ScenarioPlanEvidence,
	maxConcurrentRequests uint64,
) (deliveryStats, error) {
	steps := plan.Steps()
	groups := plan.ConcurrencyGroups()

	stats := newDeliveryStats(uint64(len(steps)))

	if len(groups) != 1 {
		return stats, errors.New("concurrent execution requires exactly one concurrency group")
	}

	group := groups[0]
	if group.WorkerCount() > maxConcurrentRequests {
		return stats, errors.New("concurrency group exceeds max concurrent requests limit")
	}
	if group.WorkerCount() != uint64(len(steps)) {
		return stats, errors.New("concurrency group worker count does not match planned steps")
	}

	grouped := make(map[uint64]struct{}, len(group.ScenarioSteps()))
	for _, step := range group.ScenarioSteps() {
		grouped[step] = struct{}{}
	}
	for _, step := range steps {
		if _, ok := grouped[step.ScenarioStep()]; !ok {
			return stats, errors.New("concurrent plan contains an ungrouped step")
		}
	}

	events := make(map[model.EventID]model.LogicalEvent, len(plan.Events()))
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
	jobs := make([]concurrentDeliveryJob, 0, len(steps))

	// Materialize and record every delivery before releasing the barrier.
	for _, step := range steps {
		if err := ctx.Err(); err != nil {
			stats.unmaterialized = uint64(len(steps)) - stats.materialized
			stats.failed = true
			return stats, nil
		}

		event, ok := events[step.EventID()]
		if !ok {
			return stats, errors.New("planned step references unknown event")
		}

		attempts[step.EventID()]++
		attemptNumber := attempts[step.EventID()]

		deliveryID, err := newDeliveryID()
		if err != nil {
			return stats, err
		}

		attempt, err := model.NewDeliveryAttempt(
			deliveryID,
			step.EventID(),
			attemptNumber,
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
			&scenarioID,
			nil,
			&eventID,
			&deliveryID,
		)
		if err != nil {
			return stats, err
		}

		elapsed := time.Since(runOrigin)
		if elapsed < 0 {
			return stats, errors.New("negative runner elapsed time")
		}

		startedPayload, err := evidence.NewDeliveryStartedPayload(
			attemptNumber,
			step.ScenarioStep(),
			uint64(elapsed),
		)
		if err != nil {
			return stats, err
		}

		appendCommand, err := evidence.NewAppendCommand(
			deliveryContext,
			startedPayload,
		)
		if err != nil {
			return stats, err
		}

		if _, err := r.evidence.Append(appendCommand); err != nil {
			return stats, err
		}

		stats.materialized++
		stats.started++

		jobs = append(jobs, concurrentDeliveryJob{
			step:    step,
			command: command,
			context: deliveryContext,
			attempt: attemptNumber,
		})
	}

	if uint64(len(jobs)) != group.WorkerCount() {
		stats.unmaterialized = uint64(len(steps)) - stats.materialized
		stats.failed = true
		return stats, nil
	}

	// All workers exist and wait on the same release channel.
	release := make(chan struct{})
	results := make(chan concurrentDeliveryResult, len(jobs))

	for _, job := range jobs {
		job := job
		go func() {
			<-release
			result, err := r.delivery.Deliver(ctx, job.command)
			results <- concurrentDeliveryResult{
				job:    job,
				result: result,
				err:    err,
			}
		}()
	}

	close(release)

	collected := make(map[uint64]concurrentDeliveryResult, len(jobs))
	for range jobs {
		result := <-results
		collected[result.job.step.ScenarioStep()] = result
	}

	// Evidence terminal records are appended deterministically by plan order.
	for _, job := range jobs {
		execution, ok := collected[job.step.ScenarioStep()]
		if !ok {
			return stats, errors.New("concurrent worker result is missing")
		}

		result := execution.result
		outcome := result.Outcome()
		if outcome == "" {
			outcome = model.TransportOutcomeUnknown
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

		_, hasCompletedAt := result.CompletedAt()
		interrupted := ctx.Err() != nil &&
			execution.err != nil &&
			!hasCompletedAt

		if interrupted {
			reason := "CONTEXT_CANCELLED"
			if errors.Is(ctx.Err(), context.DeadlineExceeded) {
				reason = "DEADLINE_EXCEEDED"
			}

			payload, err := evidence.NewDeliveryInterruptedPayload(
				job.attempt,
				reason,
				outcome,
				nil,
				nil,
			)
			if err != nil {
				return stats, err
			}

			appendCommand, err := evidence.NewAppendCommand(job.context, payload)
			if err != nil {
				return stats, err
			}

			if _, err := r.evidence.Append(appendCommand); err != nil {
				return stats, err
			}

			stats.interrupted++
			stats.failed = true
			continue
		}

		if startNS != nil && endNS != nil {
			if *endNS < *startNS {
				return stats, errors.New("adapter interval has negative duration")
			}

			duration := *endNS - *startNS
			durationNS = &duration

			stats.intervals[job.step.ScenarioStep()] = evidence.OverlapInterval{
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
		if execution.err != nil && category == nil {
			value := model.ErrorTransport
			category = &value
		}

		payload, err := evidence.NewDeliveryCompletedPayload(
			outcome,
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

		appendCommand, err := evidence.NewAppendCommand(job.context, payload)
		if err != nil {
			return stats, err
		}

		if _, err := r.evidence.Append(appendCommand); err != nil {
			return stats, err
		}

		stats.completed++

		if execution.err != nil || category != nil ||
			outcome != model.TransportResponseReceived {
			stats.failed = true
		}
	}

	intervals := make([]evidence.OverlapInterval, 0, len(stats.intervals))
	for _, interval := range stats.intervals {
		intervals = append(intervals, interval)
	}

	measurement, err := evidence.MeasureOverlap(
		intervals,
		group.MinOverlapAttempts(),
	)
	if err != nil {
		return stats, err
	}

	overlapEvidence, err := evidence.NewOverlapMeasurement(
		group.GroupID(),
		measurement.MaxSimultaneousAttempts,
		measurement.QualifyingDurationNS,
	)
	if err != nil {
		return stats, err
	}

	stats.overlaps = append(stats.overlaps, overlapEvidence)

	if uint64(len(stats.intervals)) != group.WorkerCount() ||
		measurement.ValidIntervals != group.WorkerCount() ||
		measurement.ValidIntervals < group.MinOverlapAttempts() {
		stats.concurrencyFailed = true
		stats.unmet = append(stats.unmet, "CONCURRENCY_EVIDENCE_INSUFFICIENT")
	} else if measurement.QualifyingDurationNS < group.MinOverlapDurationNS() {
		stats.concurrencyFailed = true
		stats.unmet = append(stats.unmet, "CONCURRENCY_OVERLAP_BELOW_THRESHOLD")
	}

	return stats, nil
}
