package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"
)

func TestLostAckAndRetry(t *testing.T) {
	tests := []struct {
		name          string
		safe          bool
		wantProcessed uint64
	}{
		{name: "vulnerable processes duplicate", safe: false, wantProcessed: 2},
		{name: "safe deduplicates retry", safe: true, wantProcessed: 1},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := newServer(tt.safe, true)
			mux := http.NewServeMux()
			mux.HandleFunc("/events", s.handleEvent)
			mux.HandleFunc("/state", s.handleState)

			ts := httptest.NewServer(mux)
			defer ts.Close()

			payload := `{"operation_id":"synthetic-op-1"}`

			resp, err := ts.Client().Post(
				ts.URL+"/events",
				"application/json",
				strings.NewReader(payload),
			)
			if err == nil {
				if resp != nil {
					resp.Body.Close()
				}
				t.Fatal("first request should lose its acknowledgement")
			}

			resp, err = ts.Client().Post(
				ts.URL+"/events",
				"application/json",
				strings.NewReader(payload),
			)
			if err != nil {
				t.Fatalf("retry request failed: %v", err)
			}
			resp.Body.Close()

			if resp.StatusCode != http.StatusOK {
				t.Fatalf("retry status = %d, want %d", resp.StatusCode, http.StatusOK)
			}

			resp, err = ts.Client().Get(ts.URL + "/state")
			if err != nil {
				t.Fatalf("state request failed: %v", err)
			}
			defer resp.Body.Close()

			var got state
			if err := json.NewDecoder(resp.Body).Decode(&got); err != nil {
				t.Fatalf("decode state: %v", err)
			}

			if got.ProcessedCount != tt.wantProcessed {
				t.Fatalf("processed_count = %d, want %d", got.ProcessedCount, tt.wantProcessed)
			}
			if !got.Operations["synthetic-op-1"] {
				t.Fatal("operation was not recorded")
			}
		})
	}
}

func TestOutOfOrderHandling(t *testing.T) {
	for _, test := range []struct {
		name           string
		safe           bool
		wantOrder      []uint64
		wantOutOfOrder uint64
	}{
		{
			name:           "vulnerable preserves arrival order",
			safe:           false,
			wantOrder:      []uint64{2, 1},
			wantOutOfOrder: 1,
		},
		{
			name:           "safe restores logical order",
			safe:           true,
			wantOrder:      []uint64{1, 2},
			wantOutOfOrder: 0,
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			s := newServer(test.safe, false)
			s.process(request{OperationID: "operation-2", Version: 2})
			s.process(request{OperationID: "operation-1", Version: 1})

			if s.state.OutOfOrderCount != test.wantOutOfOrder {
				t.Fatalf("out-of-order count = %d, want %d",
					s.state.OutOfOrderCount, test.wantOutOfOrder)
			}
			if len(s.state.AppliedVersions) != len(test.wantOrder) {
				t.Fatalf("applied versions = %v, want %v",
					s.state.AppliedVersions, test.wantOrder)
			}
			for i, version := range test.wantOrder {
				if s.state.AppliedVersions[i] != version {
					t.Fatalf("applied versions = %v, want %v",
						s.state.AppliedVersions, test.wantOrder)
				}
			}
			if s.state.ProcessedCount != 2 {
				t.Fatalf("processed count = %d, want 2", s.state.ProcessedCount)
			}
		})
	}
}

func TestConcurrentRequestsTrackOverlap(t *testing.T) {
	s := newServer(false, false)
	s.processingDelay = 100 * time.Millisecond
	ts := httptest.NewServer(http.HandlerFunc(s.handleEvent))
	defer ts.Close()

	start := make(chan struct{})
	errs := make(chan error, 2)
	var wg sync.WaitGroup

	for i := 1; i <= 2; i++ {
		wg.Add(1)
		go func(version int) {
			defer wg.Done()
			<-start

			body := strings.NewReader(fmt.Sprintf(
				`{"operation_id":"operation-%d","version":%d}`,
				version, version,
			))
			req, err := http.NewRequest(http.MethodPost, ts.URL, body)
			if err != nil {
				errs <- err
				return
			}
			req.Header.Set("Content-Type", "application/json")
			resp, err := http.DefaultClient.Do(req)
			if err != nil {
				errs <- err
				return
			}
			defer resp.Body.Close()
			if resp.StatusCode != http.StatusOK {
				errs <- fmt.Errorf("unexpected status: %d", resp.StatusCode)
			}
		}(i)
	}

	close(start)
	wg.Wait()
	close(errs)

	for err := range errs {
		if err != nil {
			t.Fatal(err)
		}
	}

	s.mu.Lock()
	maxActive := s.state.MaxActiveRequests
	processed := s.state.ProcessedCount
	s.mu.Unlock()

	if maxActive < 2 {
		t.Fatalf("max active requests = %d, want at least 2", maxActive)
	}
	if processed != 2 {
		t.Fatalf("processed count = %d, want 2", processed)
	}
}
