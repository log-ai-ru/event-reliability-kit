package evidence

import (
	"errors"
	"fmt"

	"github.com/log-ai-ru/event-reliability-kit/internal/model"
)

func (c *Collector) Finalize(request FinalizationRequest) (Snapshot, error) {
	c.mu.Lock()
	defer c.mu.Unlock()

	if c.finalized {
		return Snapshot{}, errors.New("collector is already finalized")
	}

	if !c.started || len(c.events) == 0 {
		return Snapshot{}, errors.New("RunStarted is required before finalization")
	}
	runStarted, ok := c.events[0].payload.(RunStartedPayload)
	if !ok {
		return Snapshot{}, errors.New("invalid RunStarted evidence payload")
	}
	if uint64(len(c.events)) >= runStarted.EffectiveConfig().Limits().MaxEvents() {
		return Snapshot{}, errors.New("maximum evidence event count exceeded")
	}

	if len(c.state.scenarios) == 0 {
		return Snapshot{}, errors.New("at least one scenario is required")
	}

	if err := c.state.validateFinalState(); err != nil {
		return Snapshot{}, err
	}

	summary, err := c.deriveRunSummary()
	if err != nil {
		return Snapshot{}, err
	}

	expectedStatus, err := c.deriveExperimentStatus()
	if err != nil {
		return Snapshot{}, err
	}

	if request.ExperimentStatus() != expectedStatus {
		return Snapshot{}, fmt.Errorf(
			"experiment status mismatch: supplied %s, evidence requires %s",
			request.ExperimentStatus(),
			expectedStatus,
		)
	}

	eventCount := uint64(len(c.events) + 1)

	payload, err := newRunFinalizedPayload(
		expectedStatus,
		eventCount,
		summary,
	)
	if err != nil {
		return Snapshot{}, err
	}

	clockTime := c.clock()
	if clockTime.IsZero() {
		return Snapshot{}, errors.New("collector clock returned zero timestamp")
	}

	elapsed := clockTime.Sub(c.runOrigin)
	if elapsed < 0 {
		return Snapshot{}, errors.New("collector clock precedes run origin")
	}

	finalEvent, err := newEvidenceEvent(
		eventCount,
		clockTime.UTC(),
		uint64(elapsed),
		EnvelopeContext{},
		payload,
	)
	if err != nil {
		return Snapshot{}, err
	}

	candidate := make([]EvidenceEvent, len(c.events)+1)
	copy(candidate, c.events)
	candidate[len(c.events)] = finalEvent

	canonicalJSON, err := canonicalizeEvents(candidate)
	if err != nil {
		return Snapshot{}, fmt.Errorf("canonical evidence serialization: %w", err)
	}

	digest, err := calculateEvidenceDigest(canonicalJSON)
	if err != nil {
		return Snapshot{}, fmt.Errorf("evidence digest: %w", err)
	}

	snapshot, err := newSnapshot(candidate, canonicalJSON, digest)
	if err != nil {
		return Snapshot{}, err
	}

	// Commit only after every validation and serialization step succeeds.
	c.events = candidate
	c.finalized = true

	return snapshot, nil
}

func (c *Collector) deriveRunSummary() (RunSummary, error) {
	var planned uint64
	var materialized uint64
	var started uint64
	var completed uint64
	var interrupted uint64
	var skipped uint64

	for _, scenario := range c.state.scenarios {
		steps := uint64(len(scenario.plan.Steps()))

		if ^uint64(0)-planned < steps {
			return RunSummary{}, errors.New("planned attempt counter overflow")
		}
		planned += steps
	}

	for _, delivery := range c.state.deliveries {
		materialized++

		if delivery.skipped {
			skipped++
			continue
		}

		if delivery.started {
			started++
		}

		switch delivery.terminalType {
		case EventDeliveryCompleted:
			completed++
		case EventDeliveryInterrupted:
			interrupted++
		default:
			return RunSummary{}, errors.New("delivery has no valid terminal event")
		}
	}

	if materialized > planned {
		return RunSummary{}, errors.New("materialized attempts exceed planned attempts")
	}

	if ^uint64(0)-completed < interrupted {
		return RunSummary{}, errors.New("completed attempt counter overflow")
	}

	if completed+interrupted != started {
		return RunSummary{}, errors.New("delivery counters are inconsistent")
	}

	return newRunSummary(
		planned,
		materialized,
		started,
		completed,
		interrupted,
		skipped,
		planned-materialized,
	), nil
}

func (c *Collector) deriveExperimentStatus() (model.ExperimentStatus, error) {
	failed := false
	hasError := false

	for _, event := range c.events {
		switch payload := event.payload.(type) {
		case ScenarioCompletedPayload:
			switch payload.Status() {
			case model.ScenarioFailed:
				failed = true
			case model.ScenarioError, model.ScenarioSkipped:
				hasError = true
			case model.ScenarioPassed:
			default:
				return "", errors.New("invalid scenario status in evidence")
			}

		case InvariantEvaluatedPayload:
			switch payload.Result() {
			case model.InvariantFailed:
				failed = true
			case model.InvariantError:
				hasError = true
			case model.InvariantPassed:
			default:
				return "", errors.New("invalid invariant result in evidence")
			}

		case ObservationRecordedPayload:
			if payload.Status() == model.ObservationFailed {
				hasError = true
			}
		}
	}

	if failed {
		return model.ExperimentFail, nil
	}

	if hasError {
		return model.ExperimentError, nil
	}

	for _, scenario := range c.state.scenarios {
		if !scenario.completed {
			return "", errors.New("scenario completion evidence is missing")
		}
	}

	return model.ExperimentPass, nil
}
