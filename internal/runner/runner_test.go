package runner

import (
	"context"
	"errors"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/log-ai-ru/event-reliability-kit/internal/evaluator"
	"github.com/log-ai-ru/event-reliability-kit/internal/evidence"
	"github.com/log-ai-ru/event-reliability-kit/internal/model"
	"github.com/log-ai-ru/event-reliability-kit/internal/report"
	"github.com/log-ai-ru/event-reliability-kit/internal/scenarios"
)

func TestNewRejectsNilPorts(t *testing.T) {
	tests := []struct {
		name      string
		delivery  DeliveryPort
		oracle    ObservationPort
		evaluator InvariantEvaluator
		collector EvidenceCollector
	}{
		{"nil delivery", nil, testOracle{}, testEvaluator{}, testCollector{}},
		{"nil oracle", testDelivery{}, nil, testEvaluator{}, testCollector{}},
		{"nil evaluator", testDelivery{}, testOracle{}, nil, testCollector{}},
		{"nil collector", testDelivery{}, testOracle{}, testEvaluator{}, nil},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := New(tt.delivery, tt.oracle, tt.evaluator, tt.collector); err == nil {
				t.Fatal("expected error")
			}
		})
	}
}

type testDelivery struct{}

func (testDelivery) Deliver(context.Context, model.DeliveryCommand) (model.DeliveryResult, error) {
	return model.DeliveryResult{}, nil
}

type testOracle struct{}

func (testOracle) Observe(context.Context, model.ObservationRequest) (model.Observation, error) {
	return model.Observation{}, nil
}

type testEvaluator struct{}

func (testEvaluator) Evaluate([]model.InvariantDefinition, evaluator.ObservationSet) ([]model.InvariantResult, error) {
	return nil, nil
}

type fixedEvaluator struct {
	results []model.InvariantResult
}

func (e fixedEvaluator) Evaluate(
	[]model.InvariantDefinition,
	evaluator.ObservationSet,
) ([]model.InvariantResult, error) {
	return e.results, nil
}

func TestFixedEvaluatorReturnsConfiguredInvariant(t *testing.T) {
	actual, err := model.ParseJSONValue([]byte(`"ORACLE_SECRET_SENTINEL"`), 4096)
	if err != nil {
		t.Fatal(err)
	}
	expected, err := model.ParseJSONValue([]byte(`"SUITE_EXPECTED_SENTINEL"`), 4096)
	if err != nil {
		t.Fatal(err)
	}

	result, err := model.NewInvariantResult(
		model.InvariantID("inv-1"),
		model.InvariantPassed,
		&actual,
		&expected,
		"",
	)
	if err != nil {
		t.Fatal(err)
	}

	fixed := fixedEvaluator{results: []model.InvariantResult{result}}
	results, err := fixed.Evaluate(nil, evaluator.ObservationSet{})
	if err != nil {
		t.Fatal(err)
	}
	if len(results) != 1 {
		t.Fatalf("got %d results, want 1", len(results))
	}
}

type testCollector struct{}

func (testCollector) Append(evidence.AppendCommand) (evidence.EvidenceEvent, error) {
	return evidence.EvidenceEvent{}, nil
}

func (testCollector) Finalize(evidence.FinalizationRequest) (evidence.Snapshot, error) {
	return evidence.Snapshot{}, nil
}

func TestRunRejectsInvalidRequest(t *testing.T) {
	now := time.Now()
	collector, err := evidence.NewCollector(now, func() time.Time { return now })
	if err != nil {
		t.Fatal(err)
	}

	runner, err := New(testDelivery{}, testOracle{}, nil, collector)
	if err == nil {
		t.Fatal("expected nil evaluator rejection")
	}
	_ = runner
}

func TestRunDuplicateScenario(t *testing.T) {
	origin := time.Now()
	collector, err := evidence.NewCollector(origin, time.Now)
	if err != nil {
		t.Fatal(err)
	}

	limits, err := evidence.NewEffectiveLimits(
		uint64(time.Minute), uint64(time.Second), uint64(time.Second),
		uint64(time.Second), 4096, 4096, 4096, 1000, 4, 1, 4096, 4096,
	)
	if err != nil {
		t.Fatal(err)
	}
	network, err := evidence.NewEffectiveNetworkPolicy(
		evidence.NetworkModeLocalOnly, false, false,
	)
	if err != nil {
		t.Fatal(err)
	}
	execution, err := evidence.NewEffectiveExecutionConfig(4, 10)
	if err != nil {
		t.Fatal(err)
	}
	config, err := evidence.NewEffectiveRunConfig(limits, network, execution)
	if err != nil {
		t.Fatal(err)
	}

	targetID := model.TargetID("target-1")
	eventID := model.EventID("event-1")

	payload, err := model.ParseJSONValue([]byte(`{"value":1}`), 4096)
	if err != nil {
		t.Fatal(err)
	}
	event, err := model.NewLogicalEvent(eventID, 1, payload)
	if err != nil {
		t.Fatal(err)
	}

	parameters, err := model.ParseJSONValue([]byte(`{"repetitions":3}`), 4096)
	if err != nil {
		t.Fatal(err)
	}
	constraints, err := evidence.NewScenarioConstraints(
		uint64(time.Minute), 10,
	)
	if err != nil {
		t.Fatal(err)
	}
	input, err := scenarios.NewScenarioInput(
		"duplicate",
		[]model.LogicalEvent{event},
		[]model.TargetID{targetID},
		parameters,
		constraints,
	)
	if err != nil {
		t.Fatal(err)
	}

	status := 200
	metadata, err := model.NewResponseMetadata(nil, 0, "")
	if err != nil {
		t.Fatal(err)
	}
	deliveryResult, err := model.NewDeliveryResult(
		model.TransportResponseReceived,
		nil,
		nil,
		&status,
		metadata,
		"",
	)
	if err != nil {
		t.Fatal(err)
	}

	const secretMarker = "ERK_REDACTION_SENTINEL_7f3a91"
	state, err := model.ParseJSONValue([]byte(`{"count":3,"private_marker":"ERK_REDACTION_SENTINEL_7f3a91"}`), 4096)
	if err != nil {
		t.Fatal(err)
	}

	runner, err := New(
		staticDelivery{result: deliveryResult},
		staticOracle{targetID: targetID, state: state},
		testEvaluator{},
		collector,
	)
	if err != nil {
		t.Fatal(err)
	}

	result, snapshot, err := runner.Run(context.Background(), RunRequest{
		RunID:           model.RunID("run-1"),
		SuiteID:         model.SuiteID("suite-1"),
		SuiteVersion:    "1.0.0",
		SuiteDigest:     "digest",
		BinaryVersion:   "test",
		EffectiveConfig: config,
		Scenarios: []ScenarioJob{{
			ID:      model.ScenarioID("scenario-1"),
			Input:   input,
			Planner: scenarios.DuplicatePlanner{},
		}},
		TargetIDs: []model.TargetID{targetID},
	})
	if err != nil {
		t.Fatal(err)
	}
	if result.Status() != model.ExperimentPass {
		t.Fatalf("expected PASS, got %v", result.Status())
	}
	if len(result.ScenarioResults()) != 1 {
		t.Fatalf("expected one scenario result, got %d", len(result.ScenarioResults()))
	}
	if result.ScenarioResults()[0].CompletedAttempts() != 3 {
		t.Fatalf("expected 3 completed attempts, got %d",
			result.ScenarioResults()[0].CompletedAttempts())
	}

	events := snapshot.Events()
	if len(events) == 0 {
		t.Fatal("snapshot contains no events")
	}
	if events[len(events)-1].Type() != evidence.EventRunFinalized {
		t.Fatal("last evidence event is not RunFinalized")
	}

	evidenceJSON := string(snapshot.CanonicalJSON())
	if strings.Contains(evidenceJSON, secretMarker) {
		t.Fatal("Oracle state leaked into evidence")
	}
	if !strings.Contains(evidenceJSON, `"redacted"`) ||
		!strings.Contains(evidenceJSON, `"POLICY_RESTRICTED"`) {
		t.Fatal("evidence does not contain the Oracle state redaction marker")
	}
}

type staticDelivery struct {
	result model.DeliveryResult
}

func (d staticDelivery) Deliver(
	context.Context,
	model.DeliveryCommand,
) (model.DeliveryResult, error) {
	return d.result, nil
}

type staticOracle struct {
	targetID model.TargetID
	state    model.JSONValue
}

func (o staticOracle) Observe(
	_ context.Context,
	request model.ObservationRequest,
) (model.Observation, error) {
	return model.NewAcquiredObservation(
		o.targetID,
		"",
		o.state,
		time.Now(),
	)
}

func TestRunRedactsInvariantActualButPreservesExpected(t *testing.T) {
	origin := time.Now()
	collector, err := evidence.NewCollector(origin, time.Now)
	if err != nil {
		t.Fatal(err)
	}

	config := testRunConfig(t)
	targetID := model.TargetID("target-1")

	eventPayload, err := model.ParseJSONValue([]byte(`{"value":1}`), 4096)
	if err != nil {
		t.Fatal(err)
	}
	event, err := model.NewLogicalEvent(model.EventID("event-1"), 1, eventPayload)
	if err != nil {
		t.Fatal(err)
	}

	parameters, err := model.ParseJSONValue([]byte(`{"repetitions":2}`), 4096)
	if err != nil {
		t.Fatal(err)
	}
	constraints, err := evidence.NewScenarioConstraints(uint64(time.Minute), 10)
	if err != nil {
		t.Fatal(err)
	}
	input, err := scenarios.NewScenarioInput(
		"duplicate", []model.LogicalEvent{event},
		[]model.TargetID{targetID}, parameters, constraints,
	)
	if err != nil {
		t.Fatal(err)
	}

	metadata, err := model.NewResponseMetadata(nil, 0, "")
	if err != nil {
		t.Fatal(err)
	}
	status := 200
	deliveryResult, err := model.NewDeliveryResult(
		model.TransportResponseReceived, nil, nil, &status, metadata, "",
	)
	if err != nil {
		t.Fatal(err)
	}

	const actualSecret = "ORACLE_SECRET_SENTINEL"
	const expectedValue = "SUITE_EXPECTED_SENTINEL"

	actual, err := model.ParseJSONValue([]byte(`"`+actualSecret+`"`), 4096)
	if err != nil {
		t.Fatal(err)
	}
	expected, err := model.ParseJSONValue([]byte(`"`+expectedValue+`"`), 4096)
	if err != nil {
		t.Fatal(err)
	}

	definition, err := model.NewInvariantDefinition(
		model.InvariantID("inv-1"), targetID, model.ObservationFinal,
		"/private_marker", model.OperatorEQ, &expected,
	)
	if err != nil {
		t.Fatal(err)
	}
	invariantResult, err := model.NewInvariantResult(
		definition.ID(), model.InvariantPassed, &actual, &expected, "",
	)
	if err != nil {
		t.Fatal(err)
	}

	runner, err := New(
		staticDelivery{result: deliveryResult},
		staticOracle{targetID: targetID, state: actual},
		fixedEvaluator{results: []model.InvariantResult{invariantResult}},
		collector,
	)
	if err != nil {
		t.Fatal(err)
	}

	result, snapshot, err := runner.Run(context.Background(), RunRequest{
		RunID:           model.RunID("run-redaction"),
		SuiteID:         model.SuiteID("suite-1"),
		SuiteVersion:    "1.0.0",
		SuiteDigest:     "digest",
		BinaryVersion:   "test",
		EffectiveConfig: config,
		Scenarios: []ScenarioJob{{
			ID:      model.ScenarioID("scenario-1"),
			Input:   input,
			Planner: scenarios.DuplicatePlanner{},
		}},
		TargetIDs:  []model.TargetID{targetID},
		Invariants: []model.InvariantDefinition{definition},
	})
	if err != nil {
		t.Fatal(err)
	}
	if result.Status() != model.ExperimentPass {
		t.Fatalf("expected PASS, got %v", result.Status())
	}

	evidenceJSON := string(snapshot.CanonicalJSON())
	if strings.Contains(evidenceJSON, actualSecret) {
		t.Fatal("Oracle actual value leaked into evidence")
	}
	if !strings.Contains(evidenceJSON, expectedValue) {
		t.Fatal("Suite expected value missing from evidence")
	}
	if !strings.Contains(evidenceJSON, `"redacted":true`) ||
		!strings.Contains(evidenceJSON, `"POLICY_RESTRICTED"`) {
		t.Fatal("redaction marker missing from invariant evidence")
	}
	if !strings.Contains(evidenceJSON, `"result":"PASS"`) {
		t.Fatal("invariant PASS result missing from evidence")
	}

	document, err := report.NewDocument(result, snapshot)
	if err != nil {
		t.Fatal(err)
	}

	jsonReport, err := document.JSON()
	if err != nil {
		t.Fatal(err)
	}
	markdownReport, err := document.Markdown()
	if err != nil {
		t.Fatal(err)
	}

	for name, output := range map[string]string{
		"JSON":     string(jsonReport),
		"Markdown": string(markdownReport),
	} {
		if strings.Contains(output, actualSecret) {
			t.Errorf("%s report leaked Oracle actual value", name)
		}
		if !strings.Contains(output, expectedValue) {
			t.Errorf("%s report omitted Suite expected value", name)
		}
		if !strings.Contains(output, "POLICY_RESTRICTED") {
			t.Errorf("%s report omitted redaction marker", name)
		}
	}
}

func TestRunDeliveryFailureProducesExperimentError(t *testing.T) {
	origin := time.Now()
	collector, err := evidence.NewCollector(origin, time.Now)
	if err != nil {
		t.Fatal(err)
	}

	config := testRunConfig(t)
	targetID := model.TargetID("target-1")
	eventID := model.EventID("event-1")

	payload, err := model.ParseJSONValue([]byte(`{"value":1}`), 4096)
	if err != nil {
		t.Fatal(err)
	}
	event, err := model.NewLogicalEvent(eventID, 1, payload)
	if err != nil {
		t.Fatal(err)
	}
	parameters, err := model.ParseJSONValue([]byte(`{"repetitions":1}`), 4096)
	if err != nil {
		t.Fatal(err)
	}
	constraints, err := evidence.NewScenarioConstraints(uint64(time.Minute), 10)
	if err != nil {
		t.Fatal(err)
	}
	input, err := scenarios.NewScenarioInput(
		"duplicate", []model.LogicalEvent{event},
		[]model.TargetID{targetID}, parameters, constraints,
	)
	if err != nil {
		t.Fatal(err)
	}

	metadata, err := model.NewResponseMetadata(nil, 0, "")
	if err != nil {
		t.Fatal(err)
	}
	failedResult, err := model.NewDeliveryResult(
		model.TransportOutcomeUnknown, nil, nil, nil,
		metadata, model.ErrorTransport,
	)
	if err != nil {
		t.Fatal(err)
	}

	state, err := model.ParseJSONValue([]byte(`{"count":0}`), 4096)
	if err != nil {
		t.Fatal(err)
	}
	runner, err := New(
		staticDelivery{result: failedResult},
		staticOracle{targetID: targetID, state: state},
		testEvaluator{},
		collector,
	)
	if err != nil {
		t.Fatal(err)
	}

	result, snapshot, err := runner.Run(context.Background(), RunRequest{
		RunID:           model.RunID("run-failure"),
		SuiteID:         model.SuiteID("suite-1"),
		SuiteVersion:    "1.0.0",
		SuiteDigest:     "digest",
		BinaryVersion:   "test",
		EffectiveConfig: config,
		Scenarios: []ScenarioJob{{
			ID:      model.ScenarioID("scenario-1"),
			Input:   input,
			Planner: scenarios.DuplicatePlanner{},
		}},
		TargetIDs: []model.TargetID{targetID},
	})
	if err != nil {
		t.Fatal(err)
	}
	if result.Status() != model.ExperimentError {
		t.Fatalf("expected ERROR, got %v", result.Status())
	}
	if result.ScenarioResults()[0].Status() != model.ScenarioError {
		t.Fatalf("expected scenario ERROR, got %v", result.ScenarioResults()[0].Status())
	}
	if snapshot.Events()[len(snapshot.Events())-1].Type() != evidence.EventRunFinalized {
		t.Fatal("missing RunFinalized")
	}
}

type sequenceDelivery struct {
	commands []model.DeliveryCommand
	results  []model.DeliveryResult
	errs     []error
}

func (d *sequenceDelivery) Deliver(
	_ context.Context,
	command model.DeliveryCommand,
) (model.DeliveryResult, error) {
	index := len(d.commands)
	d.commands = append(d.commands, command)
	if index >= len(d.results) {
		return model.DeliveryResult{}, errors.New("unexpected delivery attempt")
	}
	return d.results[index], d.errs[index]
}

func TestRunAmbiguousAckPreservesUnknownOutcomeAfterRetry(t *testing.T) {
	origin := time.Now()
	collector, err := evidence.NewCollector(origin, time.Now)
	if err != nil {
		t.Fatal(err)
	}

	targetID := model.TargetID("target-1")
	eventID := model.EventID("event-1")

	payload, err := model.ParseJSONValue([]byte(`{"value":1}`), 4096)
	if err != nil {
		t.Fatal(err)
	}
	event, err := model.NewLogicalEvent(eventID, 1, payload)
	if err != nil {
		t.Fatal(err)
	}

	parameters, err := model.ParseJSONValue([]byte(`{}`), 4096)
	if err != nil {
		t.Fatal(err)
	}
	constraints, err := evidence.NewScenarioConstraints(uint64(time.Minute), 2)
	if err != nil {
		t.Fatal(err)
	}
	input, err := scenarios.NewScenarioInput(
		"ambiguous-ack",
		[]model.LogicalEvent{event},
		[]model.TargetID{targetID},
		parameters,
		constraints,
	)
	if err != nil {
		t.Fatal(err)
	}

	metadata, err := model.NewResponseMetadata(nil, 0, "")
	if err != nil {
		t.Fatal(err)
	}
	unknown, err := model.NewDeliveryResult(
		model.TransportOutcomeUnknown, nil, nil, nil,
		metadata, model.ErrorTransport,
	)
	if err != nil {
		t.Fatal(err)
	}
	status := 200
	received, err := model.NewDeliveryResult(
		model.TransportResponseReceived, nil, nil, &status,
		metadata, "",
	)
	if err != nil {
		t.Fatal(err)
	}

	state, err := model.ParseJSONValue([]byte(`{"count":1}`), 4096)
	if err != nil {
		t.Fatal(err)
	}
	delivery := &sequenceDelivery{
		results: []model.DeliveryResult{unknown, received},
		errs:    []error{errors.New("acknowledgement lost"), nil},
	}

	runner, err := New(
		delivery,
		staticOracle{targetID: targetID, state: state},
		testEvaluator{},
		collector,
	)
	if err != nil {
		t.Fatal(err)
	}

	result, snapshot, err := runner.Run(context.Background(), RunRequest{
		RunID:           model.RunID("run-ambiguous-ack"),
		SuiteID:         model.SuiteID("suite-1"),
		SuiteVersion:    "1.0.0",
		SuiteDigest:     "digest",
		BinaryVersion:   "test",
		EffectiveConfig: testRunConfig(t),
		Scenarios: []ScenarioJob{{
			ID:      model.ScenarioID("scenario-1"),
			Input:   input,
			Planner: scenarios.AmbiguousAckPlanner{},
		}},
		TargetIDs: []model.TargetID{targetID},
	})
	if err != nil {
		t.Fatal(err)
	}

	if result.Status() != model.ExperimentError {
		t.Fatalf("expected experiment ERROR, got %v", result.Status())
	}
	if len(delivery.commands) != 2 {
		t.Fatalf("expected 2 delivery attempts, got %d", len(delivery.commands))
	}

	first := delivery.commands[0]
	second := delivery.commands[1]

	if first.LogicalEvent().ID() != second.LogicalEvent().ID() {
		t.Fatal("retry must use the same logical event ID")
	}
	if first.Attempt().EventID() != second.Attempt().EventID() {
		t.Fatal("retry attempts must reference the same event ID")
	}
	if first.Attempt().ID() == second.Attempt().ID() {
		t.Fatal("retry must use a new delivery ID")
	}
	if first.Attempt().AttemptNumber() != 1 || second.Attempt().AttemptNumber() != 2 {
		t.Fatalf(
			"expected attempt numbers 1 and 2, got %d and %d",
			first.Attempt().AttemptNumber(),
			second.Attempt().AttemptNumber(),
		)
	}

	scenariosResult := result.ScenarioResults()
	if len(scenariosResult) != 1 || scenariosResult[0].Status() != model.ScenarioError {
		t.Fatal("expected the ambiguous-ack scenario to remain in ERROR")
	}

	var completed int
	for _, event := range snapshot.Events() {
		if event.Type() == evidence.EventDeliveryCompleted {
			completed++
		}
	}
	if completed != 2 {
		t.Fatalf("expected 2 DeliveryCompleted events, got %d", completed)
	}
	if snapshot.Events()[len(snapshot.Events())-1].Type() != evidence.EventRunFinalized {
		t.Fatal("missing RunFinalized")
	}
}

func testRunConfig(t *testing.T) evidence.EffectiveRunConfig {
	t.Helper()

	limits, err := evidence.NewEffectiveLimits(
		uint64(time.Minute), uint64(time.Second), uint64(time.Second),
		uint64(time.Second), 4096, 4096, 4096, 1000, 4, 1, 4096, 4096,
	)
	if err != nil {
		t.Fatal(err)
	}
	network, err := evidence.NewEffectiveNetworkPolicy(
		evidence.NetworkModeLocalOnly, false, false,
	)
	if err != nil {
		t.Fatal(err)
	}
	execution, err := evidence.NewEffectiveExecutionConfig(4, 10)
	if err != nil {
		t.Fatal(err)
	}
	config, err := evidence.NewEffectiveRunConfig(limits, network, execution)
	if err != nil {
		t.Fatal(err)
	}
	return config
}

type failingOracle struct{}

func (failingOracle) Observe(context.Context, model.ObservationRequest) (model.Observation, error) {
	return model.Observation{}, errors.New("oracle unavailable")
}

func TestRunOracleFailureProducesExperimentError(t *testing.T) {
	origin := time.Now()
	collector, err := evidence.NewCollector(origin, time.Now)
	if err != nil {
		t.Fatal(err)
	}

	targetID := model.TargetID("target-1")
	eventID := model.EventID("event-1")

	payload, err := model.ParseJSONValue([]byte(`{"value":1}`), 4096)
	if err != nil {
		t.Fatal(err)
	}
	event, err := model.NewLogicalEvent(eventID, 1, payload)
	if err != nil {
		t.Fatal(err)
	}
	parameters, err := model.ParseJSONValue([]byte(`{"repetitions":1}`), 4096)
	if err != nil {
		t.Fatal(err)
	}
	constraints, err := evidence.NewScenarioConstraints(uint64(time.Minute), 10)
	if err != nil {
		t.Fatal(err)
	}
	input, err := scenarios.NewScenarioInput(
		"duplicate",
		[]model.LogicalEvent{event},
		[]model.TargetID{targetID},
		parameters,
		constraints,
	)
	if err != nil {
		t.Fatal(err)
	}

	metadata, err := model.NewResponseMetadata(nil, 0, "")
	if err != nil {
		t.Fatal(err)
	}
	status := 200
	deliveryResult, err := model.NewDeliveryResult(
		model.TransportResponseReceived,
		nil,
		nil,
		&status,
		metadata,
		"",
	)
	if err != nil {
		t.Fatal(err)
	}

	runner, err := New(
		staticDelivery{result: deliveryResult},
		failingOracle{},
		testEvaluator{},
		collector,
	)
	if err != nil {
		t.Fatal(err)
	}

	result, snapshot, err := runner.Run(context.Background(), RunRequest{
		RunID:           model.RunID("run-oracle-error"),
		SuiteID:         model.SuiteID("suite-1"),
		SuiteVersion:    "1.0.0",
		SuiteDigest:     "digest",
		BinaryVersion:   "test",
		EffectiveConfig: testRunConfig(t),
		Scenarios: []ScenarioJob{{
			ID:      model.ScenarioID("scenario-1"),
			Input:   input,
			Planner: scenarios.DuplicatePlanner{},
		}},
		TargetIDs: []model.TargetID{targetID},
	})
	if err != nil {
		t.Fatal(err)
	}
	if result.Status() != model.ExperimentError {
		t.Fatalf("expected ERROR, got %v", result.Status())
	}

	var failedObservations int
	for _, event := range snapshot.Events() {
		if event.Type() != evidence.EventObservationRecorded {
			continue
		}
		payload, ok := event.Payload().(evidence.ObservationRecordedPayload)
		if !ok {
			t.Fatal("invalid observation evidence payload")
		}
		if payload.Status() == model.ObservationFailed {
			failedObservations++
		}
	}
	if failedObservations != 2 {
		t.Fatalf("expected 2 failed observations, got %d", failedObservations)
	}
}

type concurrentTestDelivery struct {
	participants int32
	entered      atomic.Int32
	active       atomic.Int32
	maxActive    atomic.Int32
	release      chan struct{}
	releaseOnce  sync.Once
}

func newConcurrentTestDelivery(participants int32) *concurrentTestDelivery {
	return &concurrentTestDelivery{
		participants: participants,
		release:      make(chan struct{}),
	}
}

func (d *concurrentTestDelivery) Deliver(
	ctx context.Context,
	_ model.DeliveryCommand,
) (model.DeliveryResult, error) {
	started := time.Now()

	active := d.active.Add(1)
	for {
		maximum := d.maxActive.Load()
		if active <= maximum || d.maxActive.CompareAndSwap(maximum, active) {
			break
		}
	}

	if d.entered.Add(1) == d.participants {
		d.releaseOnce.Do(func() {
			close(d.release)
		})
	}

	select {
	case <-d.release:
	case <-ctx.Done():
		d.active.Add(-1)
		return model.DeliveryResult{}, ctx.Err()
	}

	time.Sleep(15 * time.Millisecond)
	completed := time.Now()
	d.active.Add(-1)

	status := 200
	metadata, err := model.NewResponseMetadata(nil, 0, "")
	if err != nil {
		return model.DeliveryResult{}, err
	}

	return model.NewDeliveryResult(
		model.TransportResponseReceived,
		&started,
		&completed,
		&status,
		metadata,
		"",
	)
}

func TestRunConcurrentScenarioMeasuresRealOverlap(t *testing.T) {
	const workers = 3

	origin := time.Now()
	collector, err := evidence.NewCollector(origin, time.Now)
	if err != nil {
		t.Fatal(err)
	}

	targetID := model.TargetID("target-concurrent")
	events := make([]model.LogicalEvent, 0, workers)

	payload, err := model.ParseJSONValue([]byte(`{"value":1}`), 4096)
	if err != nil {
		t.Fatal(err)
	}

	for i := 0; i < workers; i++ {
		event, err := model.NewLogicalEvent(
			model.EventID("event-"+string(rune('1'+i))),
			1,
			payload,
		)
		if err != nil {
			t.Fatal(err)
		}
		events = append(events, event)
	}

	parameters, err := model.ParseJSONValue(
		[]byte(`{"min_overlap_attempts":2,"min_overlap_duration":"1ms"}`),
		4096,
	)
	if err != nil {
		t.Fatal(err)
	}

	constraints, err := evidence.NewScenarioConstraints(
		uint64(time.Minute),
		workers,
	)
	if err != nil {
		t.Fatal(err)
	}

	input, err := scenarios.NewScenarioInput(
		"concurrent",
		events,
		[]model.TargetID{targetID},
		parameters,
		constraints,
	)
	if err != nil {
		t.Fatal(err)
	}

	state, err := model.ParseJSONValue([]byte(`{"count":3}`), 4096)
	if err != nil {
		t.Fatal(err)
	}

	delivery := newConcurrentTestDelivery(workers)

	runner, err := New(
		delivery,
		staticOracle{targetID: targetID, state: state},
		testEvaluator{},
		collector,
	)
	if err != nil {
		t.Fatal(err)
	}

	result, snapshot, err := runner.Run(context.Background(), RunRequest{
		RunID:           model.RunID("run-concurrent"),
		SuiteID:         model.SuiteID("suite-concurrent"),
		SuiteVersion:    "1.0.0",
		SuiteDigest:     "digest",
		BinaryVersion:   "test",
		EffectiveConfig: testRunConfig(t),
		Scenarios: []ScenarioJob{{
			ID:      model.ScenarioID("scenario-concurrent"),
			Input:   input,
			Planner: scenarios.ConcurrentPlanner{},
		}},
		TargetIDs: []model.TargetID{targetID},
	})
	if err != nil {
		t.Fatal(err)
	}

	if got := delivery.maxActive.Load(); got != workers {
		t.Fatalf("expected %d simultaneously active deliveries, got %d", workers, got)
	}

	if result.Status() != model.ExperimentPass {
		t.Fatalf("expected experiment PASS, got %v", result.Status())
	}

	scenariosResult := result.ScenarioResults()
	if len(scenariosResult) != 1 {
		t.Fatalf("expected one scenario result, got %d", len(scenariosResult))
	}

	if scenariosResult[0].Status() != model.ScenarioPassed {
		t.Fatalf("expected scenario PASS, got %v", scenariosResult[0].Status())
	}

	if scenariosResult[0].CompletedAttempts() != workers {
		t.Fatalf("expected %d completed attempts, got %d",
			workers, scenariosResult[0].CompletedAttempts())
	}

	var foundCompletion bool

	for _, event := range snapshot.Events() {
		if event.Type() != evidence.EventScenarioCompleted {
			continue
		}

		completion, ok := event.Payload().(evidence.ScenarioCompletedPayload)
		if !ok {
			t.Fatal("invalid ScenarioCompleted payload")
		}

		measurements := completion.OverlapMeasurements()
		if len(measurements) != 1 {
			t.Fatalf("expected one overlap measurement, got %d", len(measurements))
		}

		if measurements[0].MaxSimultaneousAttempts() != workers {
			t.Fatalf("expected max overlap %d, got %d",
				workers, measurements[0].MaxSimultaneousAttempts())
		}

		if measurements[0].QualifyingDurationNS() == 0 {
			t.Fatal("expected positive qualifying overlap duration")
		}

		foundCompletion = true
	}

	if !foundCompletion {
		t.Fatal("ScenarioCompleted evidence not found")
	}
}

type serializedConcurrentTestDelivery struct {
	mu sync.Mutex
}

func (d *serializedConcurrentTestDelivery) Deliver(
	ctx context.Context,
	_ model.DeliveryCommand,
) (model.DeliveryResult, error) {
	d.mu.Lock()
	defer d.mu.Unlock()

	started := time.Now()

	select {
	case <-time.After(5 * time.Millisecond):
	case <-ctx.Done():
		return model.DeliveryResult{}, ctx.Err()
	}

	completed := time.Now()
	status := 200
	metadata, err := model.NewResponseMetadata(nil, 0, "")
	if err != nil {
		return model.DeliveryResult{}, err
	}

	return model.NewDeliveryResult(
		model.TransportResponseReceived,
		&started,
		&completed,
		&status,
		metadata,
		"",
	)
}

func TestRunConcurrentScenarioRejectsInsufficientOverlap(t *testing.T) {
	origin := time.Now()
	collector, err := evidence.NewCollector(origin, time.Now)
	if err != nil {
		t.Fatal(err)
	}

	const workers = 3

	targetID := model.TargetID("target-serial")
	events := make([]model.LogicalEvent, 0, workers)

	payload, err := model.ParseJSONValue([]byte(`{"value":1}`), 4096)
	if err != nil {
		t.Fatal(err)
	}

	for i := 0; i < workers; i++ {
		event, err := model.NewLogicalEvent(
			model.EventID("serial-event-"+string(rune('1'+i))),
			1,
			payload,
		)
		if err != nil {
			t.Fatal(err)
		}
		events = append(events, event)
	}

	parameters, err := model.ParseJSONValue(
		[]byte(`{"min_overlap_attempts":2,"min_overlap_duration":"1ms"}`),
		4096,
	)
	if err != nil {
		t.Fatal(err)
	}

	constraints, err := evidence.NewScenarioConstraints(
		uint64(time.Minute),
		workers,
	)
	if err != nil {
		t.Fatal(err)
	}

	input, err := scenarios.NewScenarioInput(
		"concurrent",
		events,
		[]model.TargetID{targetID},
		parameters,
		constraints,
	)
	if err != nil {
		t.Fatal(err)
	}

	state, err := model.ParseJSONValue([]byte(`{"count":3}`), 4096)
	if err != nil {
		t.Fatal(err)
	}

	runner, err := New(
		&serializedConcurrentTestDelivery{},
		staticOracle{targetID: targetID, state: state},
		testEvaluator{},
		collector,
	)
	if err != nil {
		t.Fatal(err)
	}

	result, snapshot, err := runner.Run(context.Background(), RunRequest{
		RunID:           model.RunID("run-insufficient-overlap"),
		SuiteID:         model.SuiteID("suite-concurrent"),
		SuiteVersion:    "1.0.0",
		SuiteDigest:     "digest",
		BinaryVersion:   "test",
		EffectiveConfig: testRunConfig(t),
		Scenarios: []ScenarioJob{{
			ID:      model.ScenarioID("scenario-insufficient-overlap"),
			Input:   input,
			Planner: scenarios.ConcurrentPlanner{},
		}},
		TargetIDs: []model.TargetID{targetID},
	})
	if err != nil {
		t.Fatal(err)
	}

	if result.Status() != model.ExperimentError {
		t.Fatalf("expected experiment ERROR, got %v", result.Status())
	}

	scenarioResults := result.ScenarioResults()
	if len(scenarioResults) != 1 {
		t.Fatalf("expected one scenario result, got %d", len(scenarioResults))
	}

	if scenarioResults[0].Status() != model.ScenarioError {
		t.Fatalf("expected scenario ERROR, got %v", scenarioResults[0].Status())
	}

	found := false
	for _, event := range snapshot.Events() {
		if event.Type() != evidence.EventScenarioCompleted {
			continue
		}

		completion, ok := event.Payload().(evidence.ScenarioCompletedPayload)
		if !ok {
			t.Fatal("invalid ScenarioCompleted payload")
		}

		measurements := completion.OverlapMeasurements()
		if len(measurements) != 1 {
			t.Fatalf("expected one overlap measurement, got %d", len(measurements))
		}

		if measurements[0].MaxSimultaneousAttempts() >= 2 {
			t.Fatalf("expected overlap below 2, got %d",
				measurements[0].MaxSimultaneousAttempts())
		}

		found = true
	}

	if !found {
		t.Fatal("ScenarioCompleted evidence not found")
	}
}

func TestRunConcurrentScenarioRejectsWorkerLimitExceeded(t *testing.T) {
	origin := time.Now()
	collector, err := evidence.NewCollector(origin, time.Now)
	if err != nil {
		t.Fatal(err)
	}

	const workers = 3
	targetID := model.TargetID("target-limit")
	payload, err := model.ParseJSONValue([]byte(`{"value":1}`), 4096)
	if err != nil {
		t.Fatal(err)
	}

	events := make([]model.LogicalEvent, 0, workers)
	for i := 0; i < workers; i++ {
		event, err := model.NewLogicalEvent(
			model.EventID("limit-event-"+string(rune('1'+i))), 1, payload,
		)
		if err != nil {
			t.Fatal(err)
		}
		events = append(events, event)
	}

	parameters, err := model.ParseJSONValue(
		[]byte(`{"min_overlap_attempts":2,"min_overlap_duration":"1ms"}`), 4096,
	)
	if err != nil {
		t.Fatal(err)
	}

	constraints, err := evidence.NewScenarioConstraints(uint64(time.Minute), workers)
	if err != nil {
		t.Fatal(err)
	}

	input, err := scenarios.NewScenarioInput(
		"concurrent", events, []model.TargetID{targetID}, parameters, constraints,
	)
	if err != nil {
		t.Fatal(err)
	}

	state, err := model.ParseJSONValue([]byte(`{"count":3}`), 4096)
	if err != nil {
		t.Fatal(err)
	}

	delivery := newConcurrentTestDelivery(workers)
	runner, err := New(
		delivery,
		staticOracle{targetID: targetID, state: state},
		testEvaluator{},
		collector,
	)
	if err != nil {
		t.Fatal(err)
	}

	config := testRunConfig(t)
	limits, err := evidence.NewEffectiveLimits(
		uint64(time.Minute), uint64(time.Second), uint64(time.Second),
		uint64(time.Second), 4096, 4096, 4096, 1000, 2, 1, 4096, 4096,
	)
	if err != nil {
		t.Fatal(err)
	}
	network, err := evidence.NewEffectiveNetworkPolicy(
		evidence.NetworkModeLocalOnly, false, false,
	)
	if err != nil {
		t.Fatal(err)
	}
	execution, err := evidence.NewEffectiveExecutionConfig(4, 10)
	if err != nil {
		t.Fatal(err)
	}
	config, err = evidence.NewEffectiveRunConfig(limits, network, execution)
	if err != nil {
		t.Fatal(err)
	}

	_, _, err = runner.Run(context.Background(), RunRequest{
		RunID:           model.RunID("run-worker-limit"),
		SuiteID:         model.SuiteID("suite-worker-limit"),
		SuiteVersion:    "1.0.0",
		SuiteDigest:     "digest",
		BinaryVersion:   "test",
		EffectiveConfig: config,
		Scenarios: []ScenarioJob{{
			ID:      model.ScenarioID("scenario-worker-limit"),
			Input:   input,
			Planner: scenarios.ConcurrentPlanner{},
		}},
		TargetIDs: []model.TargetID{targetID},
	})
	if err == nil {
		t.Fatal("expected worker limit error")
	}

	if got := delivery.maxActive.Load(); got != 0 {
		t.Fatalf("expected no deliveries to start, got max active %d", got)
	}
}

type cancellingConcurrentDelivery struct {
	started  chan struct{}
	returned atomic.Int32
}

func (d *cancellingConcurrentDelivery) Deliver(
	ctx context.Context,
	_ model.DeliveryCommand,
) (model.DeliveryResult, error) {
	d.started <- struct{}{}
	startedAt := time.Now()

	<-ctx.Done()

	d.returned.Add(1)

	metadata, err := model.NewResponseMetadata(nil, 0, "")
	if err != nil {
		return model.DeliveryResult{}, err
	}

	result, err := model.NewDeliveryResult(
		model.TransportOutcomeUnknown,
		&startedAt,
		nil,
		nil,
		metadata,
		model.ErrorCancelled,
	)
	if err != nil {
		return model.DeliveryResult{}, err
	}

	return result, ctx.Err()
}

func TestRunConcurrentScenarioCancellationWaitsForWorkers(t *testing.T) {
	const workers = 3

	origin := time.Now()
	collector, err := evidence.NewCollector(origin, time.Now)
	if err != nil {
		t.Fatal(err)
	}

	targetID := model.TargetID("target-cancel")
	payload, err := model.ParseJSONValue([]byte(`{"value":1}`), 4096)
	if err != nil {
		t.Fatal(err)
	}

	events := make([]model.LogicalEvent, 0, workers)
	for i := 0; i < workers; i++ {
		event, err := model.NewLogicalEvent(
			model.EventID("cancel-event-"+string(rune('1'+i))),
			1,
			payload,
		)
		if err != nil {
			t.Fatal(err)
		}
		events = append(events, event)
	}

	parameters, err := model.ParseJSONValue(
		[]byte(`{"min_overlap_attempts":2,"min_overlap_duration":"1ms"}`),
		4096,
	)
	if err != nil {
		t.Fatal(err)
	}

	constraints, err := evidence.NewScenarioConstraints(uint64(time.Minute), workers)
	if err != nil {
		t.Fatal(err)
	}

	input, err := scenarios.NewScenarioInput(
		"concurrent", events, []model.TargetID{targetID}, parameters, constraints,
	)
	if err != nil {
		t.Fatal(err)
	}

	state, err := model.ParseJSONValue([]byte(`{"count":0}`), 4096)
	if err != nil {
		t.Fatal(err)
	}

	delivery := &cancellingConcurrentDelivery{
		started: make(chan struct{}, workers),
	}

	runner, err := New(
		delivery,
		staticOracle{targetID: targetID, state: state},
		testEvaluator{},
		collector,
	)
	if err != nil {
		t.Fatal(err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	done := make(chan struct{})
	var runResult model.ExecutionResult
	var runSnapshot evidence.Snapshot
	var runErr error

	go func() {
		runResult, runSnapshot, runErr = runner.Run(ctx, RunRequest{
			RunID:           model.RunID("run-cancellation"),
			SuiteID:         model.SuiteID("suite-cancellation"),
			SuiteVersion:    "1.0.0",
			SuiteDigest:     "digest",
			BinaryVersion:   "test",
			EffectiveConfig: testRunConfig(t),
			Scenarios: []ScenarioJob{{
				ID:      model.ScenarioID("scenario-cancellation"),
				Input:   input,
				Planner: scenarios.ConcurrentPlanner{},
			}},
			TargetIDs: []model.TargetID{targetID},
		})
		close(done)
	}()

	for i := 0; i < workers; i++ {
		select {
		case <-delivery.started:
		case <-time.After(5 * time.Second):
			t.Fatal("workers did not all start")
		}
	}

	cancel()

	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("runner did not wait for workers to finish")
	}

	if runErr != nil {
		t.Fatal(runErr)
	}

	if got := delivery.returned.Load(); got != workers {
		t.Fatalf("expected all %d workers to return, got %d", workers, got)
	}

	results := runResult.ScenarioResults()
	if len(results) != 1 {
		t.Fatalf("expected one scenario result, got %d", len(results))
	}

	if results[0].Status() != model.ScenarioError {
		t.Fatalf("expected scenario ERROR, got %v", results[0].Status())
	}

	var started, interrupted, completed int

	for _, event := range runSnapshot.Events() {
		switch event.Type() {
		case evidence.EventDeliveryStarted:
			started++
		case evidence.EventDeliveryInterrupted:
			interrupted++
		case evidence.EventDeliveryCompleted:
			completed++
		}
	}

	if started != workers {
		t.Fatalf("expected %d DeliveryStarted events, got %d", workers, started)
	}
	if interrupted != workers {
		t.Fatalf("expected %d DeliveryInterrupted events, got %d", workers, interrupted)
	}
	if completed != 0 {
		t.Fatalf("expected no DeliveryCompleted events, got %d", completed)
	}
}
