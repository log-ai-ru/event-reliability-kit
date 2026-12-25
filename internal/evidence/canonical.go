package evidence

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/log-ai-ru/event-reliability-kit/internal/model"
)

func canonicalize(value any) ([]byte, error) {
	return json.Marshal(value)
}

func calculateEvidenceDigest(data []byte) (string, error) {
	if len(data) == 0 {
		return "", errors.New("canonical evidence data is required")
	}

	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:]), nil
}

func canonicalizeEvents(events []EvidenceEvent) ([]byte, error) {
	if len(events) == 0 {
		return nil, errors.New("evidence events are required")
	}

	encoded := make([]map[string]any, 0, len(events))

	for i, event := range events {
		if event.sequence != uint64(i+1) {
			return nil, errors.New("evidence event sequences must be contiguous")
		}

		payload, err := canonicalPayload(event.payload)
		if err != nil {
			return nil, fmt.Errorf("event %d payload: %w", event.sequence, err)
		}

		entry := map[string]any{
			"sequence":        event.sequence,
			"recorded_at_utc": event.recordedAtUTC.UTC().Format(time.RFC3339Nano),
			"elapsed_ns":      event.elapsedNS,
			"type":            event.Type(),
			"payload":         payload,
		}

		context := make(map[string]any)
		if value, ok := event.context.ScenarioID(); ok {
			context["scenario_id"] = value
		}
		if value, ok := event.context.TargetID(); ok {
			context["target_id"] = value
		}
		if value, ok := event.context.EventID(); ok {
			context["event_id"] = value
		}
		if value, ok := event.context.DeliveryID(); ok {
			context["delivery_id"] = value
		}
		if len(context) > 0 {
			entry["context"] = context
		}

		encoded = append(encoded, entry)
	}

	return json.Marshal(encoded)
}

func canonicalPayload(payload EventPayload) (map[string]any, error) {
	if payload == nil {
		return nil, errors.New("payload is required")
	}

	switch p := payload.(type) {
	case RunStartedPayload:
		config := p.EffectiveConfig()
		limits := config.Limits()
		network := config.NetworkPolicy()
		execution := config.Execution()

		return map[string]any{
			"suite_id":       p.SuiteID(),
			"suite_version":  p.SuiteVersion(),
			"suite_digest":   p.SuiteDigest(),
			"binary_version": p.BinaryVersion(),
			"seed":           p.Seed(),
			"effective_config": map[string]any{
				"limits": map[string]any{
					"run_timeout_ns":          limits.RunTimeoutNS(),
					"connection_timeout_ns":   limits.ConnectionTimeoutNS(),
					"request_timeout_ns":      limits.RequestTimeoutNS(),
					"observation_timeout_ns":  limits.ObservationTimeoutNS(),
					"max_payload_bytes":       limits.MaxPayloadBytes(),
					"max_response_bytes":      limits.MaxResponseBytes(),
					"max_observation_bytes":   limits.MaxObservationBytes(),
					"max_events":              limits.MaxEvents(),
					"max_concurrent_requests": limits.MaxConcurrentRequests(),
					"max_redirects":           limits.MaxRedirects(),
					"max_oracle_output_bytes": limits.MaxOracleOutputBytes(),
					"max_report_bytes":        limits.MaxReportBytes(),
				},
				"network_policy": map[string]any{
					"mode":      network.Mode(),
					"redirects": network.Redirects(),
					"proxies":   network.Proxies(),
				},
				"execution": map[string]any{
					"max_scenarios": execution.MaxScenarios(),
					"max_attempts":  execution.MaxAttempts(),
				},
			},
		}, nil

	case ScenarioPlannedPayload:
		parameters, err := canonicalJSONValue(p.EffectiveParameters())
		if err != nil {
			return nil, err
		}

		plan := p.Plan()
		events := make([]any, 0, len(plan.Events()))
		for _, event := range plan.Events() {
			value, err := canonicalJSONValue(event.Payload())
			if err != nil {
				return nil, err
			}
			events = append(events, map[string]any{
				"event_id":      event.EventID(),
				"version":       event.Version(),
				"logical_order": event.LogicalOrder(),
				"payload":       value,
			})
		}

		steps := make([]any, 0, len(plan.Steps()))
		for _, step := range plan.Steps() {
			steps = append(steps, map[string]any{
				"scenario_step": step.ScenarioStep(),
				"event_id":      step.EventID(),
				"target_id":     step.TargetID(),
				"order":         step.Order(),
			})
		}

		groups := make([]any, 0, len(plan.ConcurrencyGroups()))
		for _, group := range plan.ConcurrencyGroups() {
			groups = append(groups, map[string]any{
				"group_id":       group.GroupID(),
				"scenario_steps": group.ScenarioSteps(),
				"worker_count":   group.WorkerCount(),
				"barrier": map[string]any{
					"participant_count": group.Barrier().ParticipantCount(),
					"release_together":  group.Barrier().ReleaseTogether(),
				},
				"min_overlap_attempts":    group.MinOverlapAttempts(),
				"min_overlap_duration_ns": group.MinOverlapDurationNS(),
			})
		}

		constraints := plan.Constraints()

		return map[string]any{
			"effective_parameters": parameters,
			"plan": map[string]any{
				"scenario_type":      plan.ScenarioType(),
				"events":             events,
				"steps":              steps,
				"concurrency_groups": groups,
				"constraints": map[string]any{
					"max_duration_ns": constraints.MaxDurationNS(),
					"max_deliveries":  constraints.MaxDeliveries(),
				},
			},
		}, nil

	case ScenarioStartedPayload:
		return map[string]any{}, nil

	case ObservationRecordedPayload:
		result := map[string]any{
			"phase":                            p.Phase(),
			"status":                           p.Status(),
			"observation_completed_elapsed_ns": p.ObservationCompletedElapsedNS(),
		}
		if value, ok := p.OracleID(); ok {
			result["oracle_id"] = value
		}
		if value, ok := p.SafeState(); ok {
			encoded, err := canonicalJSONValue(value)
			if err != nil {
				return nil, err
			}
			result["safe_state"] = encoded
		}
		if value, ok := p.ErrorCategory(); ok {
			result["error_category"] = value
		}
		if p.StateDigest() != "" {
			result["state_digest"] = p.StateDigest()
		}
		return result, nil

	case DeliverySkippedPayload:
		return map[string]any{
			"attempt_number": p.AttemptNumber(),
			"scenario_step":  p.ScenarioStep(),
			"skip_reason":    p.SkipReason(),
		}, nil

	case DeliveryStartedPayload:
		return map[string]any{
			"attempt_number":               p.AttemptNumber(),
			"scenario_step":                p.ScenarioStep(),
			"runner_dispatched_elapsed_ns": p.RunnerDispatchedElapsedNS(),
		}, nil

	case DeliveryCompletedPayload:
		result := map[string]any{
			"transport_outcome": p.TransportOutcome(),
			"response_metadata": canonicalResponseMetadata(p.ResponseMetadata()),
		}
		if value, ok := p.AdapterElapsedStartNS(); ok {
			result["adapter_elapsed_start_ns"] = value
		}
		if value, ok := p.AdapterElapsedEndNS(); ok {
			result["adapter_elapsed_end_ns"] = value
		}
		if value, ok := p.DurationNS(); ok {
			result["duration_ns"] = value
		}
		if value, ok := p.HTTPStatus(); ok {
			result["http_status"] = value
		}
		if value, ok := p.ErrorCategory(); ok {
			result["error_category"] = value
		}
		return result, nil

	case DeliveryInterruptedPayload:
		result := map[string]any{
			"attempt_number":      p.AttemptNumber(),
			"interruption_reason": p.InterruptionReason(),
			"transport_outcome":   p.TransportOutcome(),
		}
		if value, ok := p.AdapterElapsedStartNS(); ok {
			result["adapter_elapsed_start_ns"] = value
		}
		if value, ok := p.AdapterElapsedEndNS(); ok {
			result["adapter_elapsed_end_ns"] = value
		}
		return result, nil

	case FaultInjectionRecordedPayload:
		if !p.IsValid() {
			return nil, errors.New("invalid fault injection payload")
		}
		return map[string]any{
			"fault_point":                p.FaultPoint(),
			"triggered":                  p.Triggered(),
			"commit_confirmed":           p.CommitConfirmed(),
			"acknowledgement_suppressed": p.AcknowledgementSuppressed(),
		}, nil

	case ScenarioCompletedPayload:
		measurements := make([]any, 0, len(p.OverlapMeasurements()))
		for _, measurement := range p.OverlapMeasurements() {
			measurements = append(measurements, map[string]any{
				"group_id":                  measurement.GroupID(),
				"max_simultaneous_attempts": measurement.MaxSimultaneousAttempts(),
				"qualifying_duration_ns":    measurement.QualifyingDurationNS(),
			})
		}

		result := map[string]any{
			"status":                  p.Status(),
			"planned_attempts":        p.PlannedAttempts(),
			"materialized_attempts":   p.MaterializedAttempts(),
			"started_attempts":        p.StartedAttempts(),
			"completed_attempts":      p.CompletedAttempts(),
			"interrupted_attempts":    p.InterruptedAttempts(),
			"skipped_attempts":        p.SkippedAttempts(),
			"unmaterialized_attempts": p.UnmaterializedAttempts(),
			"overlap_measurements":    measurements,
			"unmet_requirements":      p.UnmetRequirements(),
		}
		if value, ok := p.ErrorCategory(); ok {
			result["error_category"] = value
		}
		return result, nil

	case InvariantEvaluatedPayload:
		result := map[string]any{
			"invariant_id": p.InvariantID(),
			"path":         p.Path(),
			"operator":     p.Operator(),
			"result":       p.Result(),
			"diagnostic":   p.Diagnostic(),
		}
		if value, ok := p.Actual(); ok {
			encoded, err := canonicalJSONValue(value)
			if err != nil {
				return nil, err
			}
			result["actual"] = encoded
		}
		if value, ok := p.Expected(); ok {
			encoded, err := canonicalJSONValue(value)
			if err != nil {
				return nil, err
			}
			result["expected"] = encoded
		}
		if value, ok := p.ErrorCategory(); ok {
			result["error_category"] = value
		}
		return result, nil

	case RunFinalizedPayload:
		summary := p.Summary()
		return map[string]any{
			"experiment_status": p.ExperimentStatus(),
			"evidence_complete": p.EvidenceComplete(),
			"event_count":       p.EventCount(),
			"summary": map[string]any{
				"planned_attempts":        summary.PlannedAttempts(),
				"materialized_attempts":   summary.MaterializedAttempts(),
				"started_attempts":        summary.StartedAttempts(),
				"completed_attempts":      summary.CompletedAttempts(),
				"interrupted_attempts":    summary.InterruptedAttempts(),
				"skipped_attempts":        summary.SkippedAttempts(),
				"unmaterialized_attempts": summary.UnmaterializedAttempts(),
			},
		}, nil

	default:
		return nil, fmt.Errorf("unsupported evidence payload type %T", payload)
	}
}

func canonicalJSONValue(value model.JSONValue) (json.RawMessage, error) {
	data := value.CanonicalBytes()
	if len(data) == 0 {
		return nil, errors.New("invalid JSON value")
	}
	return json.RawMessage(data), nil
}

func canonicalResponseMetadata(metadata model.ResponseMetadata) map[string]any {
	headers := make([]any, 0, len(metadata.Headers()))
	for _, header := range metadata.Headers() {
		headers = append(headers, map[string]any{
			"name":  header.Name(),
			"value": header.Value(),
		})
	}

	return map[string]any{
		"headers":        headers,
		"bytes_received": metadata.BytesReceived(),
		"body_digest":    metadata.BodyDigest(),
	}
}
