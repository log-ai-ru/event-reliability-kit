package http

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/log-ai-ru/event-reliability-kit/internal/model"
	"github.com/log-ai-ru/event-reliability-kit/internal/netpolicy"
)

func testCommand(t *testing.T, targetID model.TargetID) model.DeliveryCommand {
	t.Helper()

	payload, err := model.ParseJSONValue([]byte(`{"order_id":"synthetic-1"}`), 1024)
	if err != nil {
		t.Fatal(err)
	}

	event, err := model.NewLogicalEvent("event-1", 1, payload)
	if err != nil {
		t.Fatal(err)
	}

	attempt, err := model.NewDeliveryAttempt("delivery-1", event.ID(), 1)
	if err != nil {
		t.Fatal(err)
	}

	command, err := model.NewDeliveryCommand(event, attempt, targetID)
	if err != nil {
		t.Fatal(err)
	}
	return command
}

func TestAdapterDeliver(t *testing.T) {
	var received bool

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Errorf("method = %q, want POST", r.Method)
		}

		body, err := io.ReadAll(r.Body)
		if err != nil {
			t.Errorf("read request body: %v", err)
		}
		if string(body) != `{"order_id":"synthetic-1"}` {
			t.Errorf("unexpected request body: %s", body)
		}

		received = true
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusAccepted)
		_, _ = w.Write([]byte(`{"accepted":true}`))
	}))
	defer server.Close()

	adapter, err := NewAdapter(Config{
		Targets: []TargetConfig{
			{
				ID:     "target-1",
				URL:    server.URL,
				Method: http.MethodPost,
			},
		},
		NetworkMode:           netpolicy.NetworkModeLocalOnly,
		ConnectionTimeoutNS:   1_000_000_000,
		RequestTimeoutNS:      2_000_000_000,
		MaxPayloadBytes:       1024,
		MaxResponseBytes:      1024,
		MaxConcurrentRequests: 2,
	})
	if err != nil {
		t.Fatal(err)
	}
	defer adapter.Close()

	result, err := adapter.Deliver(context.Background(), testCommand(t, "target-1"))
	if err != nil {
		t.Fatal(err)
	}

	if result.Outcome() != model.TransportResponseReceived {
		t.Fatalf("outcome = %q", result.Outcome())
	}
	status, ok := result.HTTPStatus()
	if !ok || status != http.StatusAccepted {
		t.Fatalf("unexpected HTTP status: %d, present=%t", status, ok)
	}
	if !received {
		t.Fatal("server did not receive request")
	}
}

func TestAdapterRejectsUnknownTarget(t *testing.T) {
	adapter, err := NewAdapter(Config{
		Targets: []TargetConfig{
			{
				ID:     "target-1",
				URL:    "http://127.0.0.1:8080",
				Method: http.MethodPost,
			},
		},
		NetworkMode:           netpolicy.NetworkModeLocalOnly,
		ConnectionTimeoutNS:   1_000_000_000,
		RequestTimeoutNS:      2_000_000_000,
		MaxPayloadBytes:       1024,
		MaxResponseBytes:      1024,
		MaxConcurrentRequests: 2,
	})
	if err != nil {
		t.Fatal(err)
	}
	defer adapter.Close()

	result, err := adapter.Deliver(context.Background(), testCommand(t, "unknown"))
	if err == nil {
		t.Fatal("expected unknown target error")
	}
	if result.Outcome() != model.TransportNotSent {
		t.Fatalf("outcome = %q, want NOT_SENT", result.Outcome())
	}
}

func TestAdapterTreatsHTTP500AsReceivedResponse(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "synthetic failure", http.StatusInternalServerError)
	}))
	defer server.Close()

	adapter, err := NewAdapter(Config{
		Targets: []TargetConfig{{
			ID: "target-1", URL: server.URL, Method: http.MethodPost,
		}},
		NetworkMode:           netpolicy.NetworkModeLocalOnly,
		ConnectionTimeoutNS:   1_000_000_000,
		RequestTimeoutNS:      2_000_000_000,
		MaxPayloadBytes:       1024,
		MaxResponseBytes:      1024,
		MaxConcurrentRequests: 2,
	})
	if err != nil {
		t.Fatal(err)
	}
	defer adapter.Close()

	result, err := adapter.Deliver(context.Background(), testCommand(t, "target-1"))
	if err != nil {
		t.Fatal(err)
	}

	status, ok := result.HTTPStatus()
	if !ok || status != http.StatusInternalServerError {
		t.Fatalf("unexpected HTTP status: %d, present=%t", status, ok)
	}
	if result.Outcome() != model.TransportResponseReceived {
		t.Fatalf("unexpected outcome: %s", result.Outcome())
	}
}

func TestAdapterRejectsOversizedResponse(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte("0123456789"))
	}))
	defer server.Close()

	adapter, err := NewAdapter(Config{
		Targets: []TargetConfig{{
			ID: "target-1", URL: server.URL, Method: http.MethodPost,
		}},
		NetworkMode:           netpolicy.NetworkModeLocalOnly,
		ConnectionTimeoutNS:   1_000_000_000,
		RequestTimeoutNS:      2_000_000_000,
		MaxPayloadBytes:       1024,
		MaxResponseBytes:      4,
		MaxConcurrentRequests: 2,
	})
	if err != nil {
		t.Fatal(err)
	}
	defer adapter.Close()

	result, err := adapter.Deliver(context.Background(), testCommand(t, "target-1"))
	if err == nil {
		t.Fatal("expected response size error")
	}
	if result.Outcome() != model.TransportResponseReceived {
		t.Fatalf("unexpected outcome: %s", result.Outcome())
	}
}

func TestConfigRejectsInvalidNetworkMode(t *testing.T) {
	config := validTestConfig()
	config.NetworkMode = "invalid-mode"

	if err := config.Validate(); err == nil {
		t.Fatal("expected invalid network mode error")
	}
}

func TestConfigRejectsOverflowingLimits(t *testing.T) {
	tests := []struct {
		name   string
		mutate func(*Config)
	}{
		{
			name: "connection timeout",
			mutate: func(c *Config) {
				c.ConnectionTimeoutNS = ^uint64(0)
			},
		},
		{
			name: "request timeout",
			mutate: func(c *Config) {
				c.RequestTimeoutNS = ^uint64(0)
			},
		},
		{
			name: "response size",
			mutate: func(c *Config) {
				c.MaxResponseBytes = ^uint64(0)
			},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			config := validTestConfig()
			test.mutate(&config)

			if err := config.Validate(); err == nil {
				t.Fatal("expected configuration validation error")
			}
		})
	}
}

func validTestConfig() Config {
	return Config{
		Targets: []TargetConfig{{
			ID:     "target-1",
			URL:    "http://127.0.0.1:8080",
			Method: http.MethodPost,
		}},
		NetworkMode:           netpolicy.NetworkModeLocalOnly,
		ConnectionTimeoutNS:   1_000_000_000,
		RequestTimeoutNS:      2_000_000_000,
		MaxPayloadBytes:       1024,
		MaxResponseBytes:      1024,
		MaxConcurrentRequests: 2,
	}
}

func TestConfigRejectsRestrictedHeaders(t *testing.T) {
	for _, name := range []string{
		"Host",
		"Content-Length",
		"Transfer-Encoding",
		"Connection",
		"Upgrade",
	} {
		t.Run(name, func(t *testing.T) {
			config := validTestConfig()
			config.Targets[0].Headers = http.Header{
				name: []string{"synthetic"},
			}
			if err := config.Validate(); err == nil {
				t.Fatal("expected restricted header error")
			}
		})
	}
}

func TestConfigRejectsHeaderInjection(t *testing.T) {
	config := validTestConfig()
	config.Targets[0].Headers = http.Header{
		"X-Test": []string{"safe\r\nInjected: true"},
	}
	if err := config.Validate(); err == nil {
		t.Fatal("expected header injection validation error")
	}
}

func TestConfigAcceptsSafeHeaders(t *testing.T) {
	config := validTestConfig()
	config.Targets[0].Headers = http.Header{
		"X-Test": []string{"synthetic-value"},
	}
	if err := config.Validate(); err != nil {
		t.Fatalf("unexpected validation error: %v", err)
	}
}

func TestAdapterCancellationReturnsUnknownOutcome(t *testing.T) {
	started := make(chan struct{})
	release := make(chan struct{})

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		close(started)
		<-release
	}))
	defer server.Close()

	config := validTestConfig()
	config.Targets[0].URL = server.URL

	adapter, err := NewAdapter(config)
	if err != nil {
		t.Fatal(err)
	}
	defer adapter.Close()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	type deliveryResult struct {
		result model.DeliveryResult
		err    error
	}
	resultCh := make(chan deliveryResult, 1)

	go func() {
		result, err := adapter.Deliver(ctx, testCommand(t, "target-1"))
		resultCh <- deliveryResult{result: result, err: err}
	}()

	select {
	case <-started:
	case <-time.After(3 * time.Second):
		close(release)
		t.Fatal("server did not receive request")
	}

	cancel()
	close(release)

	select {
	case delivery := <-resultCh:
		if delivery.err == nil {
			t.Fatal("expected cancellation error")
		}
		if delivery.result.Outcome() != model.TransportOutcomeUnknown {
			t.Fatalf("outcome = %q, want OUTCOME_UNKNOWN", delivery.result.Outcome())
		}
	case <-time.After(3 * time.Second):
		t.Fatal("delivery did not return after cancellation")
	}
}

func TestAdapterPreCancelledContextReturnsNotSent(t *testing.T) {
	received := make(chan struct{}, 1)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		received <- struct{}{}
		w.WriteHeader(http.StatusAccepted)
	}))
	defer server.Close()

	config := validTestConfig()
	config.Targets[0].URL = server.URL

	adapter, err := NewAdapter(config)
	if err != nil {
		t.Fatal(err)
	}
	defer adapter.Close()

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	result, err := adapter.Deliver(ctx, testCommand(t, config.Targets[0].ID))
	if err == nil {
		t.Fatal("expected context cancellation error")
	}
	if result.Outcome() != model.TransportNotSent {
		t.Fatalf("outcome = %q, want NOT_SENT", result.Outcome())
	}

	select {
	case <-received:
		t.Fatal("server received a request despite pre-cancelled context")
	default:
	}
}
