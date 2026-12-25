package evidence

import (
	"testing"

	"github.com/log-ai-ru/event-reliability-kit/internal/model"
)

func TestEffectiveRunConfigAccessors(t *testing.T) {
	limits, err := NewEffectiveLimits(
		1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12,
	)
	if err != nil {
		t.Fatal(err)
	}

	policy, err := NewEffectiveNetworkPolicy(NetworkModeLocalOnly, false, false)
	if err != nil {
		t.Fatal(err)
	}

	execution, err := NewEffectiveExecutionConfig(13, 14)
	if err != nil {
		t.Fatal(err)
	}

	config, err := NewEffectiveRunConfig(limits, policy, execution)
	if err != nil {
		t.Fatal(err)
	}

	gotLimits := config.Limits()
	if gotLimits.RunTimeoutNS() != 1 ||
		gotLimits.ConnectionTimeoutNS() != 2 ||
		gotLimits.RequestTimeoutNS() != 3 ||
		gotLimits.ObservationTimeoutNS() != 4 ||
		gotLimits.MaxPayloadBytes() != 5 ||
		gotLimits.MaxResponseBytes() != 6 ||
		gotLimits.MaxObservationBytes() != 7 ||
		gotLimits.MaxEvents() != 8 ||
		gotLimits.MaxConcurrentRequests() != 9 ||
		gotLimits.MaxRedirects() != 10 ||
		gotLimits.MaxOracleOutputBytes() != 11 ||
		gotLimits.MaxReportBytes() != 12 {
		t.Fatal("effective limits accessors returned unexpected values")
	}

	gotPolicy := config.NetworkPolicy()
	if gotPolicy.Mode() != NetworkModeLocalOnly ||
		gotPolicy.Redirects() ||
		gotPolicy.Proxies() {
		t.Fatal("network policy accessors returned unexpected values")
	}

	gotExecution := config.Execution()
	if gotExecution.MaxScenarios() != 13 ||
		gotExecution.MaxAttempts() != 14 {
		t.Fatal("execution config accessors returned unexpected values")
	}
}

func TestRunStartedPayloadAccessors(t *testing.T) {
	limits, err := NewEffectiveLimits(1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12)
	if err != nil {
		t.Fatal(err)
	}
	policy, err := NewEffectiveNetworkPolicy(NetworkModeLocalOnly, false, false)
	if err != nil {
		t.Fatal(err)
	}
	execution, err := NewEffectiveExecutionConfig(13, 14)
	if err != nil {
		t.Fatal(err)
	}
	config, err := NewEffectiveRunConfig(limits, policy, execution)
	if err != nil {
		t.Fatal(err)
	}

	payload, err := NewRunStartedPayload(
		model.SuiteID("suite-1"),
		"1.0.0",
		"digest",
		"dev",
		42,
		config,
	)
	if err != nil {
		t.Fatal(err)
	}

	if payload.SuiteID() != "suite-1" ||
		payload.SuiteVersion() != "1.0.0" ||
		payload.SuiteDigest() != "digest" ||
		payload.BinaryVersion() != "dev" ||
		payload.Seed() != 42 {
		t.Fatal("RunStartedPayload accessors returned unexpected values")
	}

	if payload.EffectiveConfig().Limits().RunTimeoutNS() != 1 {
		t.Fatal("RunStartedPayload lost effective configuration")
	}
}
