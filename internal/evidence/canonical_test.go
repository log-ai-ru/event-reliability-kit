package evidence

import (
	"bytes"
	"encoding/json"
	"testing"
	"time"

	"github.com/log-ai-ru/event-reliability-kit/internal/model"
)

func TestCanonicalJSONValuePreservesExactNumbers(t *testing.T) {
	value, err := model.NewJSONNumber("1e0")
	if err != nil {
		t.Fatal(err)
	}

	encoded, err := canonicalJSONValue(value)
	if err != nil {
		t.Fatal(err)
	}

	if string(encoded) != "1" {
		t.Fatalf("canonical number = %s, want 1", encoded)
	}
}

func TestCanonicalPayloadPreservesExplicitNull(t *testing.T) {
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
		t.Fatal(err)
	}

	encoded, err := canonicalPayload(payload)
	if err != nil {
		t.Fatal(err)
	}

	if string(encoded["safe_state"].(json.RawMessage)) != "null" {
		t.Fatalf("safe_state = %v, want null", encoded["safe_state"])
	}
}

func TestCanonicalPayloadOmitsAbsentOptionalFields(t *testing.T) {
	payload := NewScenarioStartedPayload()

	encoded, err := canonicalPayload(payload)
	if err != nil {
		t.Fatal(err)
	}

	if len(encoded) != 0 {
		t.Fatalf("empty payload contains fields: %v", encoded)
	}
}

func TestCanonicalizeEventsIsDeterministic(t *testing.T) {
	collector, err := newCanonicalTestCollector(t)
	if err != nil {
		t.Fatal(err)
	}

	first, err := canonicalizeEvents(collector.Events())
	if err != nil {
		t.Fatal(err)
	}
	second, err := canonicalizeEvents(collector.Events())
	if err != nil {
		t.Fatal(err)
	}

	if !bytes.Equal(first, second) {
		t.Fatal("canonical evidence serialization is not deterministic")
	}

	digest1, err := calculateEvidenceDigest(first)
	if err != nil {
		t.Fatal(err)
	}
	digest2, err := calculateEvidenceDigest(second)
	if err != nil {
		t.Fatal(err)
	}
	if digest1 != digest2 {
		t.Fatal("evidence digest is not deterministic")
	}
}

func newCanonicalTestCollector(t *testing.T) (*Collector, error) {
	t.Helper()

	origin := time.Unix(0, 0).UTC()
	collector, err := NewCollector(origin, func() time.Time {
		return origin.Add(time.Second)
	})
	if err != nil {
		return nil, err
	}

	limits, err := NewEffectiveLimits(1, 1, 1, 1, 1, 1, 1, 100, 1, 1, 1, 1)
	if err != nil {
		return nil, err
	}
	network, err := NewEffectiveNetworkPolicy(NetworkModeLocalOnly, false, false)
	if err != nil {
		return nil, err
	}
	execution, err := NewEffectiveExecutionConfig(1, 1)
	if err != nil {
		return nil, err
	}
	config, err := NewEffectiveRunConfig(limits, network, execution)
	if err != nil {
		return nil, err
	}
	payload, err := NewRunStartedPayload("suite-1", "1.0.0", "digest", "test", 1, config)
	if err != nil {
		return nil, err
	}
	command, err := NewAppendCommand(EnvelopeContext{}, payload)
	if err != nil {
		return nil, err
	}
	if _, err := collector.Append(command); err != nil {
		return nil, err
	}

	return collector, nil
}
