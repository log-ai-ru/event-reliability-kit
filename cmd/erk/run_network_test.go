package main

import (
	"context"
	"testing"

	"github.com/log-ai-ru/event-reliability-kit/internal/config"
)

func TestCheckRunNetwork(t *testing.T) {
	tests := []struct {
		name            string
		url             string
		allowExternal   bool
		confirmExternal bool
		wantErr         bool
	}{
		{
			name: "loopback without permissions",
			url:  "http://127.0.0.1:8080",
		},
		{
			name:    "public without permissions",
			url:     "https://8.8.8.8",
			wantErr: true,
		},
		{
			name:          "public with allow only",
			url:           "https://8.8.8.8",
			allowExternal: true,
			wantErr:       true,
		},
		{
			name:            "public with confirmation only",
			url:             "https://8.8.8.8",
			confirmExternal: true,
			wantErr:         true,
		},
		{
			name:            "public with both permissions",
			url:             "https://8.8.8.8",
			allowExternal:   true,
			confirmExternal: true,
		},
		{
			name:    "private address rejected",
			url:     "http://192.168.1.10:8080",
			wantErr: true,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			suite := config.Suite{
				Targets: []config.SuiteTarget{
					{URL: test.url},
				},
			}

			err := checkRunNetwork(
				context.Background(),
				suite,
				test.allowExternal,
				test.confirmExternal,
			)

			if (err != nil) != test.wantErr {
				t.Fatalf("checkRunNetwork() error = %v, wantErr %v", err, test.wantErr)
			}
		})
	}
}
