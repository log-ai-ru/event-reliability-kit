package main

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"time"

	httpadapter "github.com/log-ai-ru/event-reliability-kit/internal/adapter/http"
	"github.com/log-ai-ru/event-reliability-kit/internal/evaluator"
	"github.com/log-ai-ru/event-reliability-kit/internal/evidence"
	"github.com/log-ai-ru/event-reliability-kit/internal/model"
	"github.com/log-ai-ru/event-reliability-kit/internal/netpolicy"
	httporacle "github.com/log-ai-ru/event-reliability-kit/internal/oracle/http"
	"github.com/log-ai-ru/event-reliability-kit/internal/runner"
	"github.com/log-ai-ru/event-reliability-kit/internal/scenarios"
)

func runDemo(safe bool) error {
	mode := "vulnerable"
	wantCount := uint64(2)

	if safe {
		mode = "safe"
		wantCount = 1
	}

	s := newServer(safe, true)
	mux := http.NewServeMux()
	mux.HandleFunc("/events", s.handleEvent)
	mux.HandleFunc("/state", s.handleState)

	ts := httptest.NewServer(mux)
	defer ts.Close()

	targetID := model.TargetID("demo")
	baseURL := strings.TrimRight(ts.URL, "/")

	adapter, err := httpadapter.NewAdapter(httpadapter.Config{
		Targets: []httpadapter.TargetConfig{{
			ID:      targetID,
			URL:     baseURL + "/events",
			Method:  http.MethodPost,
			Headers: http.Header{"Content-Type": []string{"application/json"}},
		}},
		NetworkMode:           netpolicy.NetworkModeLocalOnly,
		ConnectionTimeoutNS:   uint64(5 * time.Second),
		RequestTimeoutNS:      uint64(5 * time.Second),
		MaxPayloadBytes:       4096,
		MaxResponseBytes:      4096,
		MaxConcurrentRequests: 1,
	})
	if err != nil {
		return fmt.Errorf("create HTTP adapter: %w", err)
	}

	oracle, err := httporacle.NewOracle(httporacle.Config{
		OracleID: model.OracleID("demo-oracle"),
		Targets: []httporacle.TargetConfig{{
			ID:  targetID,
			URL: baseURL + "/state",
		}},
		NetworkMode:           netpolicy.NetworkModeLocalOnly,
		ConnectionTimeoutNS:   uint64(5 * time.Second),
		MaxResponseBytes:      4096,
		MaxConcurrentRequests: 1,
	})
	if err != nil {
		return fmt.Errorf("create HTTP Oracle: %w", err)
	}

	payload, err := model.ParseJSONValue(
		[]byte(`{"operation_id":"synthetic-op-1"}`), 4096,
	)
	if err != nil {
		return fmt.Errorf("parse event payload: %w", err)
	}

	parameters, err := model.ParseJSONValue([]byte(`{}`), 4096)
	if err != nil {
		return fmt.Errorf("parse scenario parameters: %w", err)
	}

	event, err := model.NewLogicalEvent(
		model.EventID("demo-event-1"), 1, payload,
	)
	if err != nil {
		return fmt.Errorf("create logical event: %w", err)
	}

	constraints, err := evidence.NewScenarioConstraints(
		uint64(30*time.Second), 2,
	)
	if err != nil {
		return fmt.Errorf("create scenario constraints: %w", err)
	}

	input, err := scenarios.NewScenarioInput(
		"ambiguous-ack",
		[]model.LogicalEvent{event},
		[]model.TargetID{targetID},
		parameters,
		constraints,
	)
	if err != nil {
		return fmt.Errorf("create scenario input: %w", err)
	}

	expected, err := model.ParseJSONValue(
		[]byte(fmt.Sprintf("%d", wantCount)), 4096,
	)
	if err != nil {
		return fmt.Errorf("parse expected value: %w", err)
	}

	invariant, err := model.NewInvariantDefinition(
		model.InvariantID("processed-count"),
		targetID,
		model.ObservationFinal,
		"/processed_count",
		model.OperatorEQ,
		&expected,
	)
	if err != nil {
		return fmt.Errorf("create invariant: %w", err)
	}

	limits, err := evidence.NewEffectiveLimits(
		uint64(30*time.Second),
		uint64(5*time.Second),
		uint64(5*time.Second),
		uint64(5*time.Second),
		4096,
		4096,
		4096,
		1000,
		1,
		1,
		4096,
		1<<20,
	)
	if err != nil {
		return fmt.Errorf("create effective limits: %w", err)
	}

	networkPolicy, err := evidence.NewEffectiveNetworkPolicy(
		evidence.NetworkModeLocalOnly, false, false,
	)
	if err != nil {
		return fmt.Errorf("create network policy: %w", err)
	}

	execution, err := evidence.NewEffectiveExecutionConfig(1, 2)
	if err != nil {
		return fmt.Errorf("create execution config: %w", err)
	}

	effectiveConfig, err := evidence.NewEffectiveRunConfig(
		limits, networkPolicy, execution,
	)
	if err != nil {
		return fmt.Errorf("create effective run config: %w", err)
	}

	collector, err := evidence.NewCollector(time.Now(), time.Now)
	if err != nil {
		return fmt.Errorf("create evidence collector: %w", err)
	}

	r, err := runner.New(
		adapter,
		oracle,
		evaluator.DefaultEvaluator{},
		collector,
	)
	if err != nil {
		return fmt.Errorf("create runner: %w", err)
	}

	digest := sha256.Sum256([]byte("erk-vulnerable-vs-safe-demo-v1"))

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	result, snapshot, err := r.Run(ctx, runner.RunRequest{
		RunID:           model.RunID("demo-run"),
		SuiteID:         model.SuiteID("demo-suite"),
		SuiteVersion:    "1.0.0",
		SuiteDigest:     hex.EncodeToString(digest[:]),
		BinaryVersion:   "demo",
		Seed:            1,
		EffectiveConfig: effectiveConfig,
		Scenarios: []runner.ScenarioJob{{
			ID:      model.ScenarioID("ambiguous-ack"),
			Input:   input,
			Planner: scenarios.AmbiguousAckPlanner{},
		}},
		TargetIDs:  []model.TargetID{targetID},
		Invariants: []model.InvariantDefinition{invariant},
	})
	if err != nil {
		return fmt.Errorf("run experiment: %w", err)
	}

	resp, err := http.Get(baseURL + "/state")
	if err != nil {
		return fmt.Errorf("read final demo state: %w", err)
	}
	defer resp.Body.Close()

	var finalState state
	if err := json.NewDecoder(resp.Body).Decode(&finalState); err != nil {
		return fmt.Errorf("decode final demo state: %w", err)
	}

	fmt.Printf("mode: %s\n", mode)
	fmt.Printf("experiment: %s\n", result.Status())
	fmt.Printf("processed_count: %d\n", finalState.ProcessedCount)
	fmt.Printf("expected_count: %d\n", wantCount)
	fmt.Printf("invariant_value_matches: %t\n", finalState.ProcessedCount == wantCount)
	fmt.Printf("evidence_events: %d\n", len(snapshot.Events()))
	fmt.Printf("evidence_digest: %s\n", snapshot.EvidenceDigest())

	for _, scenario := range result.ScenarioResults() {
		fmt.Printf("scenario %s: %s\n", scenario.ScenarioID(), scenario.Status())
	}

	return nil
}
