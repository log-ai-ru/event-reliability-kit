package config

import (
	"github.com/log-ai-ru/event-reliability-kit/internal/model"
)

type Suite struct {
	Version    string
	Metadata   SuiteMetadata
	Targets    []SuiteTarget
	Oracle     SuiteOracle
	Limits     SuiteLimits
	Execution  SuiteExecution
	Events     []SuiteEvent
	Scenarios  []SuiteScenario
	Invariants []SuiteInvariant
}

type SuiteMetadata struct {
	ID          model.SuiteID
	Name        string
	Description string
}

type SuiteTarget struct {
	ID      model.TargetID
	URL     string
	Method  string
	Headers map[string][]string
}

type SuiteOracle struct {
	Type                  string
	ID                    model.OracleID
	Targets               []SuiteOracleTarget
	ConnectionTimeoutNS   uint64
	MaxResponseBytes      uint64
	MaxConcurrentRequests uint64
}

type SuiteOracleTarget struct {
	ID      model.TargetID
	URL     string
	Headers map[string][]string
}

type SuiteLimits struct {
	RunTimeoutNS          uint64
	ConnectionTimeoutNS   uint64
	RequestTimeoutNS      uint64
	ObservationTimeoutNS  uint64
	MaxPayloadBytes       uint64
	MaxResponseBytes      uint64
	MaxObservationBytes   uint64
	MaxEvents             uint64
	MaxConcurrentRequests uint64
	MaxRedirects          uint64
	MaxOracleOutputBytes  uint64
	MaxReportBytes        uint64
}

type SuiteExecution struct {
	MaxScenarios uint64
	MaxAttempts  uint64
}

type SuiteEvent struct {
	ID      model.EventID
	Version uint64
	Payload model.JSONValue
}

type SuiteScenario struct {
	ID          model.ScenarioID
	Type        string
	Events      []model.EventID
	Targets     []model.TargetID
	Parameters  model.JSONValue
	Constraints SuiteScenarioConstraints
}

type SuiteScenarioConstraints struct {
	MaxDurationNS uint64
	MaxDeliveries uint64
}

type SuiteInvariant struct {
	ID          model.InvariantID
	Target      model.TargetID
	Phase       model.ObservationPhase
	Path        string
	Operator    model.InvariantOperator
	Expected    model.JSONValue
	HasExpected bool
}
