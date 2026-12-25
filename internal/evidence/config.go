package evidence

import (
	"errors"

	"github.com/log-ai-ru/event-reliability-kit/internal/model"
	"github.com/log-ai-ru/event-reliability-kit/internal/netpolicy"
)

type EffectiveLimits struct {
	runTimeoutNS          uint64
	connectionTimeoutNS   uint64
	requestTimeoutNS      uint64
	observationTimeoutNS  uint64
	maxPayloadBytes       uint64
	maxResponseBytes      uint64
	maxObservationBytes   uint64
	maxEvents             uint64
	maxConcurrentRequests uint64
	maxRedirects          uint64
	maxOracleOutputBytes  uint64
	maxReportBytes        uint64
}

func NewEffectiveLimits(
	runTimeoutNS,
	connectionTimeoutNS,
	requestTimeoutNS,
	observationTimeoutNS,
	maxPayloadBytes,
	maxResponseBytes,
	maxObservationBytes,
	maxEvents,
	maxConcurrentRequests,
	maxRedirects,
	maxOracleOutputBytes,
	maxReportBytes uint64,
) (EffectiveLimits, error) {
	values := []uint64{
		runTimeoutNS, connectionTimeoutNS, requestTimeoutNS,
		observationTimeoutNS, maxPayloadBytes, maxResponseBytes,
		maxObservationBytes, maxEvents, maxConcurrentRequests,
		maxRedirects, maxOracleOutputBytes, maxReportBytes,
	}
	for _, value := range values {
		if value == 0 {
			return EffectiveLimits{}, errors.New("effective limits must be positive")
		}
	}

	return EffectiveLimits{
		runTimeoutNS:          runTimeoutNS,
		connectionTimeoutNS:   connectionTimeoutNS,
		requestTimeoutNS:      requestTimeoutNS,
		observationTimeoutNS:  observationTimeoutNS,
		maxPayloadBytes:       maxPayloadBytes,
		maxResponseBytes:      maxResponseBytes,
		maxObservationBytes:   maxObservationBytes,
		maxEvents:             maxEvents,
		maxConcurrentRequests: maxConcurrentRequests,
		maxRedirects:          maxRedirects,
		maxOracleOutputBytes:  maxOracleOutputBytes,
		maxReportBytes:        maxReportBytes,
	}, nil
}

type NetworkMode = netpolicy.NetworkMode

const (
	NetworkModeLocalOnly      = netpolicy.NetworkModeLocalOnly
	NetworkModeExternalPublic = netpolicy.NetworkModeExternalPublic
)

type EffectiveNetworkPolicy struct {
	mode      NetworkMode
	redirects bool
	proxies   bool
}

func NewEffectiveNetworkPolicy(
	mode NetworkMode,
	redirects bool,
	proxies bool,
) (EffectiveNetworkPolicy, error) {
	if mode != NetworkModeLocalOnly && mode != NetworkModeExternalPublic {
		return EffectiveNetworkPolicy{}, errors.New("invalid network mode")
	}

	return EffectiveNetworkPolicy{
		mode:      mode,
		redirects: redirects,
		proxies:   proxies,
	}, nil
}

type EffectiveExecutionConfig struct {
	maxScenarios uint64
	maxAttempts  uint64
}

func NewEffectiveExecutionConfig(
	maxScenarios uint64,
	maxAttempts uint64,
) (EffectiveExecutionConfig, error) {
	if maxScenarios == 0 || maxAttempts == 0 {
		return EffectiveExecutionConfig{}, errors.New("execution limits must be positive")
	}

	return EffectiveExecutionConfig{
		maxScenarios: maxScenarios,
		maxAttempts:  maxAttempts,
	}, nil
}

type EffectiveRunConfig struct {
	limits        EffectiveLimits
	networkPolicy EffectiveNetworkPolicy
	execution     EffectiveExecutionConfig
}

func NewEffectiveRunConfig(
	limits EffectiveLimits,
	networkPolicy EffectiveNetworkPolicy,
	execution EffectiveExecutionConfig,
) (EffectiveRunConfig, error) {
	if !validEffectiveLimits(limits) {
		return EffectiveRunConfig{}, errors.New("invalid effective limits")
	}
	if networkPolicy.mode != NetworkModeLocalOnly &&
		networkPolicy.mode != NetworkModeExternalPublic {
		return EffectiveRunConfig{}, errors.New("invalid effective network policy")
	}
	if execution.maxScenarios == 0 || execution.maxAttempts == 0 {
		return EffectiveRunConfig{}, errors.New("invalid effective execution config")
	}

	return EffectiveRunConfig{
		limits:        limits,
		networkPolicy: networkPolicy,
		execution:     execution,
	}, nil
}

func validEffectiveLimits(v EffectiveLimits) bool {
	return v.runTimeoutNS > 0 &&
		v.connectionTimeoutNS > 0 &&
		v.requestTimeoutNS > 0 &&
		v.observationTimeoutNS > 0 &&
		v.maxPayloadBytes > 0 &&
		v.maxResponseBytes > 0 &&
		v.maxObservationBytes > 0 &&
		v.maxEvents > 0 &&
		v.maxConcurrentRequests > 0 &&
		v.maxRedirects > 0 &&
		v.maxOracleOutputBytes > 0 &&
		v.maxReportBytes > 0
}

type RunStartedPayload struct {
	suiteID       model.SuiteID
	suiteVersion  string
	suiteDigest   string
	binaryVersion string
	seed          uint64
	effective     EffectiveRunConfig
}

func NewRunStartedPayload(
	suiteID model.SuiteID,
	suiteVersion string,
	suiteDigest string,
	binaryVersion string,
	seed uint64,
	effective EffectiveRunConfig,
) (RunStartedPayload, error) {
	if suiteID == "" || suiteVersion == "" ||
		suiteDigest == "" || binaryVersion == "" {
		return RunStartedPayload{}, errors.New("run started metadata is required")
	}
	if !validEffectiveLimits(effective.limits) ||
		effective.execution.maxScenarios == 0 ||
		effective.execution.maxAttempts == 0 ||
		(effective.networkPolicy.mode != NetworkModeLocalOnly &&
			effective.networkPolicy.mode != NetworkModeExternalPublic) {
		return RunStartedPayload{}, errors.New("invalid effective run config")
	}

	return RunStartedPayload{
		suiteID:       suiteID,
		suiteVersion:  suiteVersion,
		suiteDigest:   suiteDigest,
		binaryVersion: binaryVersion,
		seed:          seed,
		effective:     effective,
	}, nil
}

func (p RunStartedPayload) eventType() EventType {
	return EventRunStarted
}

// EffectiveLimits accessors.

func (l EffectiveLimits) RunTimeoutNS() uint64          { return l.runTimeoutNS }
func (l EffectiveLimits) ConnectionTimeoutNS() uint64   { return l.connectionTimeoutNS }
func (l EffectiveLimits) RequestTimeoutNS() uint64      { return l.requestTimeoutNS }
func (l EffectiveLimits) ObservationTimeoutNS() uint64  { return l.observationTimeoutNS }
func (l EffectiveLimits) MaxPayloadBytes() uint64       { return l.maxPayloadBytes }
func (l EffectiveLimits) MaxResponseBytes() uint64      { return l.maxResponseBytes }
func (l EffectiveLimits) MaxObservationBytes() uint64   { return l.maxObservationBytes }
func (l EffectiveLimits) MaxEvents() uint64             { return l.maxEvents }
func (l EffectiveLimits) MaxConcurrentRequests() uint64 { return l.maxConcurrentRequests }
func (l EffectiveLimits) MaxRedirects() uint64          { return l.maxRedirects }
func (l EffectiveLimits) MaxOracleOutputBytes() uint64  { return l.maxOracleOutputBytes }
func (l EffectiveLimits) MaxReportBytes() uint64        { return l.maxReportBytes }

// EffectiveNetworkPolicy accessors.

func (p EffectiveNetworkPolicy) Mode() NetworkMode { return p.mode }
func (p EffectiveNetworkPolicy) Redirects() bool   { return p.redirects }
func (p EffectiveNetworkPolicy) Proxies() bool     { return p.proxies }

// EffectiveExecutionConfig accessors.

func (c EffectiveExecutionConfig) MaxScenarios() uint64 { return c.maxScenarios }
func (c EffectiveExecutionConfig) MaxAttempts() uint64  { return c.maxAttempts }

// EffectiveRunConfig accessors.

func (c EffectiveRunConfig) Limits() EffectiveLimits { return c.limits }
func (c EffectiveRunConfig) NetworkPolicy() EffectiveNetworkPolicy {
	return c.networkPolicy
}
func (c EffectiveRunConfig) Execution() EffectiveExecutionConfig { return c.execution }

// RunStartedPayload accessors.

func (p RunStartedPayload) SuiteID() model.SuiteID { return p.suiteID }
func (p RunStartedPayload) SuiteVersion() string   { return p.suiteVersion }
func (p RunStartedPayload) SuiteDigest() string    { return p.suiteDigest }
func (p RunStartedPayload) BinaryVersion() string  { return p.binaryVersion }
func (p RunStartedPayload) Seed() uint64           { return p.seed }
func (p RunStartedPayload) EffectiveConfig() EffectiveRunConfig {
	return p.effective
}
