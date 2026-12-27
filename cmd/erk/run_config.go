package main

import (
	"fmt"

	"github.com/log-ai-ru/event-reliability-kit/internal/config"
	"github.com/log-ai-ru/event-reliability-kit/internal/evidence"
	"github.com/log-ai-ru/event-reliability-kit/internal/netpolicy"
)

func buildEffectiveRunConfig(
	suite config.Suite,
	allowExternal bool,
) (evidence.EffectiveRunConfig, error) {
	limits, err := evidence.NewEffectiveLimits(
		suite.Limits.RunTimeoutNS,
		suite.Limits.ConnectionTimeoutNS,
		suite.Limits.RequestTimeoutNS,
		suite.Limits.ObservationTimeoutNS,
		suite.Limits.MaxPayloadBytes,
		suite.Limits.MaxResponseBytes,
		suite.Limits.MaxObservationBytes,
		suite.Limits.MaxEvents,
		suite.Limits.MaxConcurrentRequests,
		suite.Limits.MaxRedirects,
		suite.Limits.MaxOracleOutputBytes,
		suite.Limits.MaxReportBytes,
	)
	if err != nil {
		return evidence.EffectiveRunConfig{}, fmt.Errorf("effective limits: %w", err)
	}

	mode := netpolicy.NetworkModeLocalOnly
	if allowExternal {
		mode = netpolicy.NetworkModeExternalPublic
	}

	policy, err := evidence.NewEffectiveNetworkPolicy(mode, false, false)
	if err != nil {
		return evidence.EffectiveRunConfig{}, fmt.Errorf("effective network policy: %w", err)
	}

	execution, err := evidence.NewEffectiveExecutionConfig(
		suite.Execution.MaxScenarios,
		suite.Execution.MaxAttempts,
	)
	if err != nil {
		return evidence.EffectiveRunConfig{}, fmt.Errorf("effective execution limits: %w", err)
	}

	effective, err := evidence.NewEffectiveRunConfig(limits, policy, execution)
	if err != nil {
		return evidence.EffectiveRunConfig{}, fmt.Errorf("effective run config: %w", err)
	}

	return effective, nil
}
