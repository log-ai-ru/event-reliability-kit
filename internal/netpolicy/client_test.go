package netpolicy

import (
	"net/http"
	"testing"
	"time"
)

func validHTTPClientConfig() HTTPClientConfig {
	return HTTPClientConfig{
		Mode:                   NetworkModeLocalOnly,
		DialTimeout:            time.Second,
		TLSHandshakeTimeout:    time.Second,
		ResponseHeaderTimeout:  time.Second,
		MaxResponseHeaderBytes: 1 << 20,
		MaxConnsPerHost:        2,
	}
}

func TestNewHTTPClientSecuritySettings(t *testing.T) {
	client, err := NewHTTPClient(validHTTPClientConfig())
	if err != nil {
		t.Fatal(err)
	}
	defer CloseHTTPClient(client)

	transport, ok := client.Transport.(*http.Transport)
	if !ok {
		t.Fatal("unexpected transport type")
	}

	if transport.Proxy != nil {
		t.Fatal("proxy must be disabled")
	}
	if !transport.DisableKeepAlives {
		t.Fatal("keep-alives must be disabled")
	}
	if !transport.DisableCompression {
		t.Fatal("compression must be disabled")
	}
	if transport.ForceAttemptHTTP2 {
		t.Fatal("HTTP/2 must be disabled")
	}
	if transport.TLSClientConfig == nil ||
		transport.TLSClientConfig.MinVersion != 0x0303 {
		t.Fatal("TLS minimum version must be 1.2")
	}
	if transport.DialContext == nil {
		t.Fatal("safe dialer must be configured")
	}
	if transport.DialTLSContext != nil {
		t.Fatal("DialTLSContext must be nil")
	}
	if transport.TLSNextProto == nil || len(transport.TLSNextProto) != 0 {
		t.Fatal("HTTP/2 protocol handlers must be disabled")
	}
	if transport.TLSClientConfig.InsecureSkipVerify {
		t.Fatal("TLS certificate verification must remain enabled")
	}
	if transport.TLSClientConfig.RootCAs != nil {
		t.Fatal("system root certificates must be used")
	}

	if err := client.CheckRedirect(nil, nil); err != http.ErrUseLastResponse {
		t.Fatalf("redirect policy error = %v", err)
	}
}

func TestNewHTTPClientRejectsInvalidConfig(t *testing.T) {
	tests := []struct {
		name   string
		mutate func(*HTTPClientConfig)
	}{
		{"dial timeout", func(c *HTTPClientConfig) { c.DialTimeout = 0 }},
		{"TLS timeout", func(c *HTTPClientConfig) { c.TLSHandshakeTimeout = 0 }},
		{"header timeout", func(c *HTTPClientConfig) { c.ResponseHeaderTimeout = 0 }},
		{"header size", func(c *HTTPClientConfig) { c.MaxResponseHeaderBytes = 0 }},
		{"connection limit", func(c *HTTPClientConfig) { c.MaxConnsPerHost = 0 }},
		{"network mode", func(c *HTTPClientConfig) { c.Mode = NetworkMode("invalid") }},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			config := validHTTPClientConfig()
			tt.mutate(&config)

			client, err := NewHTTPClient(config)
			if err == nil {
				CloseHTTPClient(client)
				t.Fatal("expected configuration error")
			}
		})
	}
}

func TestCloseHTTPClientNil(t *testing.T) {
	CloseHTTPClient(nil)
}
