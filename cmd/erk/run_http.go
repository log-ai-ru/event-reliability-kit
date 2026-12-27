package main

import (
	"fmt"
	"net/http"

	httpadapter "github.com/log-ai-ru/event-reliability-kit/internal/adapter/http"
	"github.com/log-ai-ru/event-reliability-kit/internal/config"
	"github.com/log-ai-ru/event-reliability-kit/internal/netpolicy"
	httporacle "github.com/log-ai-ru/event-reliability-kit/internal/oracle/http"
)

func buildHTTPAdapter(
	suite config.Suite,
	mode netpolicy.NetworkMode,
) (*httpadapter.Adapter, error) {
	targets := make([]httpadapter.TargetConfig, 0, len(suite.Targets))

	for _, target := range suite.Targets {
		targets = append(targets, httpadapter.TargetConfig{
			ID:      target.ID,
			URL:     target.URL,
			Method:  target.Method,
			Headers: http.Header(target.Headers).Clone(),
		})
	}

	adapter, err := httpadapter.NewAdapter(httpadapter.Config{
		Targets:               targets,
		NetworkMode:           mode,
		ConnectionTimeoutNS:   suite.Limits.ConnectionTimeoutNS,
		RequestTimeoutNS:      suite.Limits.RequestTimeoutNS,
		MaxPayloadBytes:       suite.Limits.MaxPayloadBytes,
		MaxResponseBytes:      suite.Limits.MaxResponseBytes,
		MaxConcurrentRequests: suite.Limits.MaxConcurrentRequests,
	})
	if err != nil {
		return nil, fmt.Errorf("create HTTP adapter: %w", err)
	}

	return adapter, nil
}

func buildHTTPOracle(
	suite config.Suite,
	mode netpolicy.NetworkMode,
) (*httporacle.Oracle, error) {
	targets := make([]httporacle.TargetConfig, 0, len(suite.Oracle.Targets))

	for _, target := range suite.Oracle.Targets {
		targets = append(targets, httporacle.TargetConfig{
			ID:      target.ID,
			URL:     target.URL,
			Headers: http.Header(target.Headers).Clone(),
		})
	}

	oracle, err := httporacle.NewOracle(httporacle.Config{
		OracleID:              suite.Oracle.ID,
		Targets:               targets,
		NetworkMode:           mode,
		ConnectionTimeoutNS:   suite.Oracle.ConnectionTimeoutNS,
		MaxResponseBytes:      suite.Oracle.MaxResponseBytes,
		MaxConcurrentRequests: suite.Oracle.MaxConcurrentRequests,
	})
	if err != nil {
		return nil, fmt.Errorf("create HTTP Oracle: %w", err)
	}

	return oracle, nil
}
