package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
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
