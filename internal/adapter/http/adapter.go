package http

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io"
	"math"
	"net/http"
	"sync"
	"time"

	"github.com/log-ai-ru/event-reliability-kit/internal/model"
	"github.com/log-ai-ru/event-reliability-kit/internal/netpolicy"
)

type Adapter struct {
	client           *http.Client
	targets          map[model.TargetID]TargetConfig
	timeout          time.Duration
	maxPayloadBytes  uint64
	maxResponseBytes int64
	mu               sync.RWMutex
}

func NewAdapter(config Config) (*Adapter, error) {
	if err := config.Validate(); err != nil {
		return nil, err
	}
	if config.ConnectionTimeoutNS > math.MaxInt64 ||
		config.RequestTimeoutNS > math.MaxInt64 {
		return nil, errors.New("HTTP timeout exceeds supported duration")
	}
	if config.MaxConcurrentRequests > uint64(math.MaxInt) {
		return nil, errors.New("concurrency limit exceeds platform capacity")
	}
	if config.MaxResponseBytes >= math.MaxInt64 {
		return nil, errors.New("maximum response size exceeds supported range")
	}

	mode := netpolicy.NetworkMode(config.NetworkMode)

	client, err := netpolicy.NewHTTPClient(netpolicy.HTTPClientConfig{
		Mode:                   mode,
		DialTimeout:            time.Duration(config.ConnectionTimeoutNS),
		TLSHandshakeTimeout:    time.Duration(config.ConnectionTimeoutNS),
		ResponseHeaderTimeout:  time.Duration(config.RequestTimeoutNS),
		MaxResponseHeaderBytes: 1 << 20,
		MaxConnsPerHost:        int(config.MaxConcurrentRequests),
	})
	if err != nil {
		return nil, err
	}

	targets := make(map[model.TargetID]TargetConfig, len(config.Targets))
	for _, target := range config.Targets {
		_, err := netpolicy.ParseDestination(target.URL)
		if err != nil {
			netpolicy.CloseHTTPClient(client)
			return nil, err
		}

		target.Headers = target.Headers.Clone()
		targets[target.ID] = target
	}

	return &Adapter{
		client:           client,
		targets:          targets,
		timeout:          time.Duration(config.RequestTimeoutNS),
		maxPayloadBytes:  config.MaxPayloadBytes,
		maxResponseBytes: int64(config.MaxResponseBytes),
	}, nil
}

func (a *Adapter) Close() {
	if a != nil {
		netpolicy.CloseHTTPClient(a.client)
	}
}

func (a *Adapter) Deliver(
	ctx context.Context,
	command model.DeliveryCommand,
) (model.DeliveryResult, error) {
	if a == nil || a.client == nil {
		return notSentResult(errors.New("HTTP adapter is not initialized"), model.ErrorConfigInvalid)
	}
	if ctx == nil {
		return notSentResult(errors.New("context is required"), model.ErrorConfigInvalid)
	}

	a.mu.RLock()
	target, ok := a.targets[command.TargetID()]
	a.mu.RUnlock()
	if !ok {
		return notSentResult(errors.New("unknown target ID"), model.ErrorConfigInvalid)
	}

	payload := command.LogicalEvent().Payload().CanonicalBytes()
	if uint64(len(payload)) > a.maxPayloadBytes {
		return notSentResult(errors.New("request payload exceeds configured limit"), model.ErrorConfigInvalid)
	}

	requestCtx, cancel := context.WithTimeout(ctx, a.timeout)
	defer cancel()

	req, err := http.NewRequestWithContext(
		requestCtx,
		target.Method,
		target.URL,
		bytes.NewReader(payload),
	)
	if err != nil {
		return notSentResult(err, model.ErrorConfigInvalid)
	}
	req.Header = target.Headers.Clone()
	if req.Header == nil {
		req.Header = make(http.Header)
	}
	req.Header.Set("Content-Type", "application/json")

	if err := requestCtx.Err(); err != nil {
		return notSentResult(err, model.ErrorCancelled)
	}

	started := time.Now()
	response, requestErr := a.client.Do(req)
	completed := time.Now()

	if requestErr != nil {
		result, resultErr := model.NewDeliveryResult(
			model.TransportOutcomeUnknown,
			&started,
			&completed,
			nil,
			model.ResponseMetadata{},
			model.ErrorTransport,
		)
		if resultErr != nil {
			return model.DeliveryResult{}, resultErr
		}
		return result, requestErr
	}
	body, readErr := io.ReadAll(io.LimitReader(
		response.Body,
		a.maxResponseBytes+1,
	))

	if int64(len(body)) > a.maxResponseBytes {
		readErr = errors.New("response body exceeds configured limit")
		body = body[:a.maxResponseBytes]
	}

	closeErr := response.Body.Close()
	if readErr == nil {
		readErr = closeErr
	}
	completed = time.Now()

	digest := sha256.Sum256(body)

	headers := make([]model.HeaderValue, 0, 4)
	for _, name := range []string{
		"content-type",
		"content-length",
		"retry-after",
		"date",
	} {
		values := response.Header.Values(name)
		if len(values) == 0 {
			continue
		}
		value, headerErr := model.NewHeaderValue(name, values[0])
		if headerErr == nil {
			headers = append(headers, value)
		}
	}

	metadata, err := model.NewResponseMetadata(
		headers,
		uint64(len(body)),
		hex.EncodeToString(digest[:]),
	)
	if err != nil {
		return model.DeliveryResult{}, err
	}

	status := response.StatusCode
	result, err := model.NewDeliveryResult(
		model.TransportResponseReceived,
		&started,
		&completed,
		&status,
		metadata,
		errorCategory(readErr),
	)
	if err != nil {
		return model.DeliveryResult{}, err
	}

	if readErr != nil {
		return result, readErr
	}

	return result, nil
}

func errorCategory(err error) model.ErrorCategory {
	if err != nil {
		return model.ErrorTransport
	}
	return ""
}

func notSentResult(cause error, category model.ErrorCategory) (model.DeliveryResult, error) {
	result, err := model.NewDeliveryResult(
		model.TransportNotSent,
		nil,
		nil,
		nil,
		model.ResponseMetadata{},
		category,
	)
	if err != nil {
		return model.DeliveryResult{}, err
	}

	return result, cause
}
