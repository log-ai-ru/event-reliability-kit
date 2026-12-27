package http

import (
	"context"
	"errors"
	"io"
	"math"
	nethttp "net/http"
	"sync"
	"time"

	"github.com/log-ai-ru/event-reliability-kit/internal/model"
	"github.com/log-ai-ru/event-reliability-kit/internal/netpolicy"
)

type Oracle struct {
	client           *nethttp.Client
	oracleID         model.OracleID
	targets          map[model.TargetID]TargetConfig
	maxResponseBytes uint64
	semaphore        chan struct{}
}

func NewOracle(config Config) (*Oracle, error) {
	if err := config.Validate(); err != nil {
		return nil, err
	}
	if config.ConnectionTimeoutNS > math.MaxInt64 {
		return nil, errors.New("connection timeout exceeds supported duration")
	}
	if config.MaxConcurrentRequests > uint64(math.MaxInt) {
		return nil, errors.New("concurrency limit exceeds platform capacity")
	}

	connectionTimeout := time.Duration(config.ConnectionTimeoutNS)

	client, err := netpolicy.NewHTTPClient(netpolicy.HTTPClientConfig{
		Mode:                   config.NetworkMode,
		DialTimeout:            connectionTimeout,
		TLSHandshakeTimeout:    connectionTimeout,
		ResponseHeaderTimeout:  connectionTimeout,
		MaxResponseHeaderBytes: 1 << 20,
		MaxConnsPerHost:        int(config.MaxConcurrentRequests),
	})
	if err != nil {
		return nil, err
	}

	targets := make(map[model.TargetID]TargetConfig, len(config.Targets))

	for _, target := range config.Targets {
		targets[target.ID] = TargetConfig{
			ID:      target.ID,
			URL:     target.URL,
			Headers: target.Headers.Clone(),
		}
	}

	return &Oracle{
		client:           client,
		oracleID:         config.OracleID,
		targets:          targets,
		maxResponseBytes: config.MaxResponseBytes,
		semaphore:        make(chan struct{}, int(config.MaxConcurrentRequests)),
	}, nil
}

func (o *Oracle) Close() {
	if o == nil || o.client == nil {
		return
	}

	netpolicy.CloseHTTPClient(o.client)
}

func (o *Oracle) Observe(
	ctx context.Context,
	request model.ObservationRequest,
) (model.Observation, error) {
	if o == nil || o.client == nil {
		return model.Observation{}, errors.New("uninitialized HTTP Oracle")
	}

	if ctx == nil {
		return model.Observation{}, errors.New("nil context")
	}

	targetID := request.TargetID()

	target, exists := o.targets[targetID]
	if !exists {
		return model.Observation{}, errors.New("unknown observation target")
	}

	if request.RunID() == "" ||
		request.SuiteID() == "" ||
		(request.Phase() != model.ObservationInitial &&
			request.Phase() != model.ObservationFinal) ||
		request.Timeout() <= 0 ||
		request.MaxBytes() == 0 {
		return model.Observation{}, errors.New("invalid observation request")
	}

	maxBytes := request.MaxBytes()
	if maxBytes > o.maxResponseBytes {
		maxBytes = o.maxResponseBytes
	}

	requestCtx, cancel := context.WithTimeout(ctx, request.Timeout())
	defer cancel()

	select {
	case o.semaphore <- struct{}{}:
		defer func() {
			<-o.semaphore
		}()

	case <-requestCtx.Done():
		category := model.ErrorTransport
		if ctx.Err() != nil {
			category = model.ErrorCancelled
		}

		return o.failed(targetID, category)
	}

	req, err := nethttp.NewRequestWithContext(
		requestCtx,
		nethttp.MethodGet,
		target.URL,
		nil,
	)
	if err != nil {
		return model.Observation{}, err
	}

	req.Header = target.Headers.Clone()
	if req.Header == nil {
		req.Header = make(nethttp.Header)
	}

	req.Header.Set("X-ERK-Run-ID", string(request.RunID()))
	req.Header.Set("X-ERK-Suite-ID", string(request.SuiteID()))
	req.Header.Set("X-ERK-Observation-Phase", string(request.Phase()))

	response, err := o.client.Do(req)
	if err != nil {
		category := model.ErrorTransport

		if ctx.Err() != nil {
			category = model.ErrorCancelled
		}

		return o.failed(targetID, category)
	}

	if maxBytes >= math.MaxInt64 {
		if closeErr := response.Body.Close(); closeErr != nil {
			return o.failed(targetID, model.ErrorTransport)
		}
		return o.failed(targetID, model.ErrorTransport)
	}

	readLimit := int64(maxBytes) + 1
	body, readErr := io.ReadAll(
		io.LimitReader(response.Body, readLimit),
	)

	closeErr := response.Body.Close()
	observedAt := time.Now()

	if requestCtx.Err() != nil {
		category := model.ErrorTransport
		if ctx.Err() != nil {
			category = model.ErrorCancelled
		}
		return o.failedAt(targetID, category, observedAt)
	}

	if readErr != nil || closeErr != nil {
		return o.failedAt(targetID, model.ErrorTransport, observedAt)
	}

	if response.StatusCode < nethttp.StatusOK ||
		response.StatusCode >= nethttp.StatusMultipleChoices {
		return o.failedAt(targetID, model.ErrorOracleUnavailable, observedAt)
	}

	if uint64(len(body)) > maxBytes {
		return o.failedAt(targetID, model.ErrorObservationInvalid, observedAt)
	}

	state, err := model.ParseJSONValue(body, maxBytes)
	if err != nil {
		return o.failedAt(targetID, model.ErrorObservationInvalid, observedAt)
	}

	observation, err := model.NewAcquiredObservation(
		targetID,
		o.oracleID,
		state,
		observedAt,
	)
	if err != nil {
		return model.Observation{}, err
	}

	return observation, nil
}

func (o *Oracle) failed(
	targetID model.TargetID,
	category model.ErrorCategory,
) (model.Observation, error) {
	return o.failedAt(targetID, category, time.Now())
}

func (o *Oracle) failedAt(
	targetID model.TargetID,
	category model.ErrorCategory,
	observedAt time.Time,
) (model.Observation, error) {
	observation, err := model.NewFailedObservation(
		targetID,
		o.oracleID,
		category,
		observedAt,
	)
	if err != nil {
		return model.Observation{}, err
	}

	return observation, nil
}

// Ensure Oracle implements the Runner observation port.
var _ interface {
	Observe(context.Context, model.ObservationRequest) (model.Observation, error)
} = (*Oracle)(nil)

// Protect against accidental concurrent mutation of future Oracle state.
var _ sync.Locker
