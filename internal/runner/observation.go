package runner

import (
	"context"
	"errors"
	"math"
	"time"

	"github.com/log-ai-ru/event-reliability-kit/internal/evidence"
	"github.com/log-ai-ru/event-reliability-kit/internal/model"
)

func (r *Runner) observeTarget(
	ctx context.Context,
	runOrigin time.Time,
	runID model.RunID,
	suiteID model.SuiteID,
	targetID model.TargetID,
	phase model.ObservationPhase,
	config evidence.EffectiveRunConfig,
) (model.Observation, error) {
	limits := config.Limits()
	observationTimeoutNS := limits.ObservationTimeoutNS()

	if observationTimeoutNS > math.MaxInt64 {
		return model.Observation{}, errors.New("observation timeout exceeds supported duration")
	}

	request, err := model.NewObservationRequest(
		runID,
		suiteID,
		targetID,
		phase,
		time.Duration(observationTimeoutNS),
		limits.MaxObservationBytes(),
	)
	if err != nil {
		return model.Observation{}, err
	}

	observation, err := r.oracle.Observe(ctx, request)
	if err != nil {
		observedAt := time.Now()
		category := model.ErrorOracleUnavailable
		observation, err = model.NewFailedObservation(
			targetID,
			"",
			category,
			observedAt,
		)
		if err != nil {
			return model.Observation{}, err
		}
	}

	if observation.TargetID() != targetID {
		return model.Observation{}, errors.New("oracle returned observation for unexpected target")
	}
	if observation.ObservedAt().IsZero() {
		return model.Observation{}, errors.New("oracle returned observation without timestamp")
	}

	var (
		oracleID      *model.OracleID
		safeState     *model.JSONValue
		errorCategory *model.ErrorCategory
	)

	if id, ok := observation.OracleID(); ok {
		oracleID = &id
	}

	if observation.Status() == model.ObservationAcquired {
		marker, markerErr := newRedactionMarker()
		if markerErr != nil {
			return model.Observation{}, markerErr
		}
		safeState = &marker
	} else {
		category, ok := observation.ErrorCategory()
		if !ok {
			return model.Observation{}, errors.New("failed observation has no error category")
		}
		errorCategory = &category
	}

	elapsed := observation.ObservedAt().Sub(runOrigin)
	if elapsed < 0 {
		return model.Observation{}, errors.New("observation timestamp precedes run origin")
	}

	payload, err := evidence.NewObservationRecordedPayload(
		phase,
		observation.Status(),
		oracleID,
		safeState,
		errorCategory,
		uint64(elapsed),
		"",
	)
	if err != nil {
		return model.Observation{}, err
	}

	targetContext, err := evidence.NewEnvelopeContext(
		nil,
		&targetID,
		nil,
		nil,
	)
	if err != nil {
		return model.Observation{}, err
	}

	command, err := evidence.NewAppendCommand(targetContext, payload)
	if err != nil {
		return model.Observation{}, err
	}

	if _, err := r.evidence.Append(command); err != nil {
		return model.Observation{}, err
	}

	return observation, nil
}

func mustJSONMember(key string, value model.JSONValue) model.JSONMember {
	member, err := model.NewJSONMember(key, value)
	if err != nil {
		panic(err)
	}
	return member
}

func newRedactionMarker() (model.JSONValue, error) {
	redactedMember, err := model.NewJSONMember(
		"redacted", model.NewJSONBoolean(true),
	)
	if err != nil {
		return model.JSONValue{}, err
	}

	reasonMember, err := model.NewJSONMember(
		"reason", model.NewJSONString("POLICY_RESTRICTED"),
	)
	if err != nil {
		return model.JSONValue{}, err
	}

	return model.NewJSONObject([]model.JSONMember{
		redactedMember,
		reasonMember,
	})
}
