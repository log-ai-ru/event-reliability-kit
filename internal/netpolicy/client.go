package netpolicy

import (
	"crypto/tls"
	"errors"
	"net/http"
	"time"
)

type HTTPClientConfig struct {
	Mode                   NetworkMode
	DialTimeout            time.Duration
	TLSHandshakeTimeout    time.Duration
	ResponseHeaderTimeout  time.Duration
	MaxResponseHeaderBytes int64
	MaxConnsPerHost        int
}

func NewHTTPClient(config HTTPClientConfig) (*http.Client, error) {
	if config.DialTimeout <= 0 ||
		config.TLSHandshakeTimeout <= 0 ||
		config.ResponseHeaderTimeout <= 0 ||
		config.MaxResponseHeaderBytes <= 0 ||
		config.MaxConnsPerHost <= 0 {
		return nil, errors.New("invalid HTTP client limits")
	}

	dialer, err := NewSafeDialer(config.Mode, config.DialTimeout)
	if err != nil {
		return nil, err
	}

	transport := &http.Transport{
		Proxy:                  nil,
		DialContext:            dialer.DialContext,
		DialTLSContext:         nil,
		TLSClientConfig:        &tls.Config{MinVersion: tls.VersionTLS12},
		TLSHandshakeTimeout:    config.TLSHandshakeTimeout,
		ResponseHeaderTimeout:  config.ResponseHeaderTimeout,
		MaxResponseHeaderBytes: config.MaxResponseHeaderBytes,
		MaxConnsPerHost:        config.MaxConnsPerHost,
		DisableKeepAlives:      true,
		DisableCompression:     true,
		ForceAttemptHTTP2:      false,
		TLSNextProto:           make(map[string]func(string, *tls.Conn) http.RoundTripper),
	}

	client := &http.Client{
		Transport: transport,
		CheckRedirect: func(
			_ *http.Request,
			_ []*http.Request,
		) error {
			return http.ErrUseLastResponse
		},
	}

	return client, nil
}

func CloseHTTPClient(client *http.Client) {
	if client == nil {
		return
	}

	if transport, ok := client.Transport.(*http.Transport); ok {
		transport.CloseIdleConnections()
	}
}
