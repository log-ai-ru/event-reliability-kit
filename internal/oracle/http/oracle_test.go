package http

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"

	"github.com/log-ai-ru/event-reliability-kit/internal/model"
	"github.com/log-ai-ru/event-reliability-kit/internal/netpolicy"
)

func testOracleConfig(serverURL string) Config {
	return Config{
		OracleID: "test-oracle",
		Targets: []TargetConfig{
			{
				ID:  "target-1",
				URL: serverURL,
			},
		},
		NetworkMode:           netpolicy.NetworkModeLocalOnly,
		ConnectionTimeoutNS:   uint64(time.Second),
		MaxResponseBytes:      1024,
		MaxConcurrentRequests: 4,
	}
}

func testObservationRequest(
	t *testing.T,
	targetID model.TargetID,
	timeout time.Duration,
	maxBytes uint64,
) model.ObservationRequest {
	t.Helper()

	request, err := model.NewObservationRequest(
		"run-1",
		"suite-1",
		targetID,
		model.ObservationFinal,
		timeout,
		maxBytes,
	)
	if err != nil {
		t.Fatalf("NewObservationRequest: %v", err)
	}

	return request
}

func testOracle(
	t *testing.T,
	serverURL string,
) *Oracle {
	t.Helper()

	oracle, err := NewOracle(testOracleConfig(serverURL))
	if err != nil {
		t.Fatalf("NewOracle: %v", err)
	}

	t.Cleanup(oracle.Close)

	return oracle
}

func assertFailedObservation(
	t *testing.T,
	observation model.Observation,
	expected model.ErrorCategory,
) {
	t.Helper()

	if observation.Status() != model.ObservationFailed {
		t.Fatalf(
			"status = %q, want %q",
			observation.Status(),
			model.ObservationFailed,
		)
	}

	category, ok := observation.ErrorCategory()
	if !ok {
		t.Fatal("failed observation has no error category")
	}

	if category != expected {
		t.Fatalf("category = %q, want %q", category, expected)
	}

	if observation.TargetID() != "target-1" {
		t.Fatalf("unexpected target ID: %q", observation.TargetID())
	}

	oracleID, ok := observation.OracleID()
	if !ok || oracleID != "test-oracle" {
		t.Fatalf("unexpected Oracle ID: %q", oracleID)
	}

	if observation.ObservedAt().IsZero() {
		t.Fatal("ObservedAt must not be zero")
	}
}

func TestObserveSuccessfulJSON(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			if r.Method != http.MethodGet {
				t.Errorf("method = %q, want GET", r.Method)
			}

			w.Header().Set("Content-Type", "application/json")
			fmt.Fprint(w, `{"count":42,"status":"ok"}`)
		},
	))
	defer server.Close()

	oracle := testOracle(t, server.URL)

	observation, err := oracle.Observe(
		context.Background(),
		testObservationRequest(t, "target-1", time.Second, 1024),
	)
	if err != nil {
		t.Fatalf("Observe: %v", err)
	}

	if observation.Status() != model.ObservationAcquired {
		t.Fatalf("unexpected status: %q", observation.Status())
	}

	state, ok := observation.State()
	if !ok {
		t.Fatal("acquired observation has no state")
	}

	if !observation.ObservedAt().IsZero() {
		// Observation time must be populated.
	} else {
		t.Fatal("ObservedAt is zero")
	}

	if !state.IsValid() {
		t.Fatal("observation state is invalid")
	}

	oracleID, ok := observation.OracleID()
	if !ok || oracleID != "test-oracle" {
		t.Fatalf("unexpected Oracle ID: %q", oracleID)
	}
}

func TestObserveSendsERKHeaders(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			expected := map[string]string{
				"X-ERK-Run-ID":            "run-1",
				"X-ERK-Suite-ID":          "suite-1",
				"X-ERK-Observation-Phase": "FINAL",
			}

			for name, value := range expected {
				if got := r.Header.Get(name); got != value {
					t.Errorf("%s = %q, want %q", name, got, value)
				}
			}

			fmt.Fprint(w, `{"ok":true}`)
		},
	))
	defer server.Close()

	oracle := testOracle(t, server.URL)

	_, err := oracle.Observe(
		context.Background(),
		testObservationRequest(t, "target-1", time.Second, 1024),
	)
	if err != nil {
		t.Fatalf("Observe: %v", err)
	}
}

func TestObserveAdditionalHeaders(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			if got := r.Header.Get("X-Test-Token"); got != "synthetic-token" {
				t.Errorf("unexpected custom header: %q", got)
			}

			fmt.Fprint(w, `{"ok":true}`)
		},
	))
	defer server.Close()

	config := testOracleConfig(server.URL)
	config.Targets[0].Headers = http.Header{
		"X-Test-Token": []string{"synthetic-token"},
	}

	oracle, err := NewOracle(config)
	if err != nil {
		t.Fatalf("NewOracle: %v", err)
	}
	defer oracle.Close()

	_, err = oracle.Observe(
		context.Background(),
		testObservationRequest(t, "target-1", time.Second, 1024),
	)
	if err != nil {
		t.Fatalf("Observe: %v", err)
	}
}

func TestObserveHTTP500(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(
		func(w http.ResponseWriter, _ *http.Request) {
			http.Error(w, "internal error", http.StatusInternalServerError)
		},
	))
	defer server.Close()

	oracle := testOracle(t, server.URL)

	observation, err := oracle.Observe(
		context.Background(),
		testObservationRequest(t, "target-1", time.Second, 1024),
	)
	if err != nil {
		t.Fatalf("Observe: %v", err)
	}

	assertFailedObservation(
		t,
		observation,
		model.ErrorOracleUnavailable,
	)
}

func TestObserveHTTP404(t *testing.T) {
	server := httptest.NewServer(http.NotFoundHandler())
	defer server.Close()

	oracle := testOracle(t, server.URL)

	observation, err := oracle.Observe(
		context.Background(),
		testObservationRequest(t, "target-1", time.Second, 1024),
	)
	if err != nil {
		t.Fatalf("Observe: %v", err)
	}

	assertFailedObservation(
		t,
		observation,
		model.ErrorOracleUnavailable,
	)
}

func TestObserveInvalidJSON(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(
		func(w http.ResponseWriter, _ *http.Request) {
			fmt.Fprint(w, `{"broken":`)
		},
	))
	defer server.Close()

	oracle := testOracle(t, server.URL)

	observation, err := oracle.Observe(
		context.Background(),
		testObservationRequest(t, "target-1", time.Second, 1024),
	)
	if err != nil {
		t.Fatalf("Observe: %v", err)
	}

	assertFailedObservation(
		t,
		observation,
		model.ErrorObservationInvalid,
	)
}

func TestObserveOversizedResponse(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(
		func(w http.ResponseWriter, _ *http.Request) {
			fmt.Fprint(w, `{"value":"this response is too large"}`)
		},
	))
	defer server.Close()

	oracle := testOracle(t, server.URL)

	observation, err := oracle.Observe(
		context.Background(),
		testObservationRequest(t, "target-1", time.Second, 8),
	)
	if err != nil {
		t.Fatalf("Observe: %v", err)
	}

	assertFailedObservation(
		t,
		observation,
		model.ErrorObservationInvalid,
	)
}

func TestObserveRequestTimeout(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			select {
			case <-r.Context().Done():
				return
			case <-time.After(300 * time.Millisecond):
				fmt.Fprint(w, `{"ok":true}`)
			}
		},
	))
	defer server.Close()

	oracle := testOracle(t, server.URL)

	observation, err := oracle.Observe(
		context.Background(),
		testObservationRequest(
			t,
			"target-1",
			50*time.Millisecond,
			1024,
		),
	)
	if err != nil {
		t.Fatalf("Observe: %v", err)
	}

	assertFailedObservation(
		t,
		observation,
		model.ErrorTransport,
	)
}

func TestObserveContextCancellation(t *testing.T) {
	started := make(chan struct{})

	server := httptest.NewServer(http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			close(started)
			<-r.Context().Done()
		},
	))
	defer server.Close()

	oracle := testOracle(t, server.URL)

	ctx, cancel := context.WithCancel(context.Background())

	done := make(chan model.Observation, 1)
	errs := make(chan error, 1)

	go func() {
		observation, err := oracle.Observe(
			ctx,
			testObservationRequest(t, "target-1", time.Second, 1024),
		)

		if err != nil {
			errs <- err
			return
		}

		done <- observation
	}()

	select {
	case <-started:
	case <-time.After(time.Second):
		cancel()
		t.Fatal("server did not receive request")
	}

	cancel()

	select {
	case err := <-errs:
		t.Fatalf("Observe: %v", err)

	case observation := <-done:
		assertFailedObservation(
			t,
			observation,
			model.ErrorCancelled,
		)

	case <-time.After(2 * time.Second):
		t.Fatal("Observe did not return after cancellation")
	}
}

func TestObserveUnknownTarget(t *testing.T) {
	server := httptest.NewServer(http.NotFoundHandler())
	defer server.Close()

	oracle := testOracle(t, server.URL)

	request := testObservationRequest(
		t,
		"unknown-target",
		time.Second,
		1024,
	)

	_, err := oracle.Observe(context.Background(), request)
	if err == nil {
		t.Fatal("expected unknown target error")
	}
}

func TestObserveDoesNotFollowRedirect(t *testing.T) {
	var destinationCalls atomic.Int32

	destination := httptest.NewServer(http.HandlerFunc(
		func(w http.ResponseWriter, _ *http.Request) {
			destinationCalls.Add(1)
			fmt.Fprint(w, `{"ok":true}`)
		},
	))
	defer destination.Close()

	source := httptest.NewServer(http.RedirectHandler(
		destination.URL,
		http.StatusFound,
	))
	defer source.Close()

	oracle := testOracle(t, source.URL)

	observation, err := oracle.Observe(
		context.Background(),
		testObservationRequest(t, "target-1", time.Second, 1024),
	)
	if err != nil {
		t.Fatalf("Observe: %v", err)
	}

	assertFailedObservation(
		t,
		observation,
		model.ErrorOracleUnavailable,
	)

	if got := destinationCalls.Load(); got != 0 {
		t.Fatalf("redirect destination called %d times", got)
	}
}

func TestObserveDoesNotRetry(t *testing.T) {
	var calls atomic.Int32

	server := httptest.NewServer(http.HandlerFunc(
		func(w http.ResponseWriter, _ *http.Request) {
			calls.Add(1)
			http.Error(w, "unavailable", http.StatusServiceUnavailable)
		},
	))
	defer server.Close()

	oracle := testOracle(t, server.URL)

	_, err := oracle.Observe(
		context.Background(),
		testObservationRequest(t, "target-1", time.Second, 1024),
	)
	if err != nil {
		t.Fatalf("Observe: %v", err)
	}

	if got := calls.Load(); got != 1 {
		t.Fatalf("request count = %d, want 1", got)
	}
}

func TestConfigValidateRejectsWhitespaceIdentifiers(t *testing.T) {
	config := testOracleConfig("http://127.0.0.1:8080")
	config.OracleID = "   "
	if err := config.Validate(); err == nil {
		t.Fatal("expected whitespace Oracle ID to be rejected")
	}

	config = testOracleConfig("http://127.0.0.1:8080")
	config.Targets[0].ID = " \t "
	if err := config.Validate(); err == nil {
		t.Fatal("expected whitespace target ID to be rejected")
	}
}
