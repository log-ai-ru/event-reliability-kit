# Event Reliability Kit — Model Contracts

**Project:** Event Reliability Kit (ERK)
**Organization:** LOG-AI (`log-ai-ru`)
**Repository:** `event-reliability-kit`
**Document:** `docs/design/MODEL-CONTRACTS.md`
**Version:** 1.0.0
**Status:** Production Contract
**Implementation language:** Go
**Dependencies:** Go standard library only

---

## 1. Purpose and authority

This document defines normative Go contracts for ERK domain models, evidence records, Collector operations, immutable data ownership and serialization boundaries.

Authority hierarchy:

1. `SPECIFICATION.md` defines product requirements and externally observable behavior.
2. `ARCHITECTURE.md` defines component boundaries, ownership, lifecycle and architectural contracts.
3. `MODEL-CONTRACTS.md` defines concrete Go representations consistent with both documents.

This document MUST NOT introduce behavior that contradicts the Specification or Architecture.

Where a declaration conflicts with either authoritative document, the authoritative document takes precedence. The discrepancy MUST be resolved before implementation.

All declarations and rules in this document are normative.

## 2. Package ownership

| Package | Responsibility |
|---|---|
| `internal/model` | Domain identifiers, logical events, delivery contracts, observations, invariant definitions and results, scenario and execution results |
| `internal/evidence` | Evidence envelope, typed payloads, append commands, Collector, finalization and immutable snapshots |
| `internal/runner` | Run lifecycle, delivery identity allocation, execution orchestration and experiment status |
| `internal/adapter/http` | HTTP delivery implementation |
| `internal/oracle` | Observation acquisition |
| `internal/evaluator` | Invariant evaluation |
| `internal/report` | Report metadata and report representation |
| `internal/output` | Artifact publication |

The `model` package MUST NOT import `evidence`, `runner`, `adapter`, `oracle`, `report` or `output`.

The `evidence` package MAY import `model`, but MUST NOT depend on Runner implementation details.

Domain models MUST NOT depend on HTTP implementation types.

Filesystem publication MUST remain separate from report encoding.

## 3. Immutability and JSON ownership

### 3.1 General rules

The following objects MUST be immutable after successful construction:

- `LogicalEvent`;
- `DeliveryAttempt`;
- `DeliveryCommand`;
- `DeliveryResult`;
- `ObservationRequest`;
- `Observation`;
- `InvariantDefinition`;
- `InvariantResult`;
- `ScenarioResult`;
- `ExecutionResult`;
- all evidence payloads;
- `EvidenceEvent`;
- `AppendCommand`;
- `Snapshot`.

All mutable fields MUST be unexported.

Constructors MUST validate inputs and establish independent ownership.

Accessors MUST return values or defensive copies.

No accessor may expose mutable internal pointers, slices, maps or byte buffers.

### 3.2 JSONKind

Package `internal/model` defines:

```go
type JSONKind uint8

const (
    JSONKindInvalid JSONKind = iota
    JSONKindNull
    JSONKindBoolean
    JSONKindString
    JSONKindNumber
    JSONKindArray
    JSONKindObject
)
```

`JSONKindInvalid` represents an uninitialized or invalid value. It MUST NOT be serialized as JSON `null`.

### 3.3 JSONValue

```go
type JSONValue struct {
    kind    JSONKind
    boolean bool
    text    string
    array   []JSONValue
    object  []JSONMember
}

func ParseJSONValue(data []byte, maxBytes uint64) (JSONValue, error)

func NewJSONNull() JSONValue
func NewJSONBoolean(value bool) JSONValue
func NewJSONString(value string) JSONValue
func NewJSONNumber(token string) (JSONValue, error)
func NewJSONArray(values []JSONValue) (JSONValue, error)
func NewJSONObject(members []JSONMember) (JSONValue, error)

func (v JSONValue) Kind() JSONKind
func (v JSONValue) IsValid() bool
func (v JSONValue) IsNull() bool
func (v JSONValue) Boolean() (bool, bool)
func (v JSONValue) StringValue() (string, bool)
func (v JSONValue) NumberString() (string, bool)
func (v JSONValue) Lookup(key string) (JSONValue, bool)
func (v JSONValue) Elements() []JSONValue
func (v JSONValue) Members() []JSONMember
func (v JSONValue) CanonicalBytes() []byte
```

The internal representation MUST be immutable after construction.

`text` is used for string and exact number representations. It MUST NOT be interpreted without checking `kind`.

The zero value MUST have `JSONKindInvalid`.

`ParseJSONValue` MUST:

- accept exactly one JSON value;
- reject trailing non-whitespace data;
- reject recursive duplicate object keys;
- enforce `maxBytes`;
- preserve array ordering;
- preserve object member names and values;
- preserve explicit `null`;
- preserve exact decimal semantics;
- reject invalid UTF-8;
- enforce the numeric limits below.

Numeric limits:

- maximum token length: 128 bytes;
- maximum significant digits: 100;
- absolute exponent: at most 1000;
- numerically equivalent representations MUST compare equal;
- no conversion through `float32` or `float64`;
- no implicit conversion between JSON types.

Object members MUST be stored independently of caller-owned maps.

Object lookup MUST distinguish an absent member from an explicit `null`.

### 3.4 JSONMember

```go
type JSONMember struct {
    key   string
    value JSONValue
}

func NewJSONMember(key string, value JSONValue) (JSONMember, error)

func (m JSONMember) Key() string
func (m JSONMember) Value() JSONValue
```

The constructor MUST reject an empty key and invalid JSON value.

`Value` MUST return an immutable value.

`Members` MUST return an independently allocated slice.

`NewJSONObject` MUST reject duplicate member names.

### 3.5 Canonical JSON

Canonical JSON MUST use:

- UTF-8;
- lexicographically sorted object keys by UTF-8 bytes;
- original array order;
- normalized exact decimal numbers;
- no insignificant whitespace;
- deterministic escaping;
- no invalid JSON values.

Canonical serialization MUST NOT depend on Go map iteration order.

## 4. Typed identifiers

Package `internal/model` defines:

```go
type RunID string
type SuiteID string
type ScenarioID string
type TargetID string
type OracleID string
type EventID string
type DeliveryID string
type InvariantID string
```

Each identifier MUST have:

- a validated constructor;
- a read-only string accessor;
- rejection of empty values;
- validation of the identifier syntax required by the authoritative configuration contract.

An identifier MUST NOT be substituted for another identifier type.

`OracleID` identifies the Oracle responsible for an observation when the Oracle contract supplies an explicit identity. An identity MUST NOT be fabricated.

## 5. Logical events and delivery contracts

### 5.1 LogicalEvent

```go
type LogicalEvent struct {
    id      EventID
    version uint64
    payload JSONValue
}

func NewLogicalEvent(
    id EventID,
    version uint64,
    payload JSONValue,
) (LogicalEvent, error)

func (e LogicalEvent) ID() EventID
func (e LogicalEvent) Version() uint64
func (e LogicalEvent) Payload() JSONValue
```

All fields are private.

The constructor MUST reject:

- empty event ID;
- zero version;
- invalid payload.

The payload MUST be immutable.

The version MUST match the logical event version in the normalized scenario plan.

A logical event MUST NOT contain delivery-specific identifiers.

### 5.2 DeliveryAttempt

```go
type DeliveryAttempt struct {
    id            DeliveryID
    eventID        EventID
    attemptNumber uint64
}

func NewDeliveryAttempt(
    id DeliveryID,
    eventID EventID,
    attemptNumber uint64,
) (DeliveryAttempt, error)

func (a DeliveryAttempt) ID() DeliveryID
func (a DeliveryAttempt) EventID() EventID
func (a DeliveryAttempt) AttemptNumber() uint64
```

All fields are required.

`attemptNumber` MUST be greater than zero.

Retries MUST retain the same logical `EventID` and use a new `DeliveryID`.

The Runner owns delivery ID and attempt number allocation.

### 5.3 DeliveryCommand

```go
type DeliveryCommand struct {
    logicalEvent LogicalEvent
    attempt      DeliveryAttempt
    targetID     TargetID
}

func NewDeliveryCommand(
    event LogicalEvent,
    attempt DeliveryAttempt,
    targetID TargetID,
) (DeliveryCommand, error)

func (c DeliveryCommand) LogicalEvent() LogicalEvent
func (c DeliveryCommand) Attempt() DeliveryAttempt
func (c DeliveryCommand) TargetID() TargetID
```

All fields are required.

The attempt's event ID MUST equal the logical event ID.

The command MUST be immutable and MUST NOT contain adapter-owned runtime state.

## 6. Transport and DeliveryResult

### 6.1 TransportOutcome

```go
type TransportOutcome string

const (
    TransportNotSent          TransportOutcome = "NOT_SENT"
    TransportResponseReceived TransportOutcome = "HTTP_RESPONSE_RECEIVED"
    TransportOutcomeUnknown   TransportOutcome = "OUTCOME_UNKNOWN"
)
```

Transport outcome describes transport evidence only.

`HTTP_RESPONSE_RECEIVED` MUST NOT imply business success.

`OUTCOME_UNKNOWN` MUST NOT imply execution or non-execution.

`NOT_SENT` is permitted only when the adapter can prove that no request data was transmitted.

### 6.2 ResponseMetadata

Package `internal/model` owns response metadata.

```go
type HeaderValue struct {
    name  string
    value string
}

type ResponseMetadata struct {
    headers       []HeaderValue
    bytesReceived uint64
    bodyDigest    string
}

func NewResponseMetadata(
    headers []HeaderValue,
    bytesReceived uint64,
    bodyDigest string,
) (ResponseMetadata, error)

func (m ResponseMetadata) Headers() []HeaderValue
func (m ResponseMetadata) BytesReceived() uint64
func (m ResponseMetadata) BodyDigest() string
```

Only explicitly allowlisted response metadata may be retained.

Arbitrary response headers MUST NOT be copied.

Header names and values MUST be bounded.

Response body contents MUST NOT be retained unless explicitly permitted by policy.

`bytesReceived` MUST describe bytes actually received.

`bodyDigest` MUST be calculated only from bytes actually received.

The digest MUST NOT imply that the entire response body was received.

The constructor and accessor MUST copy slices.

The zero value represents empty metadata.

### 6.3 DeliveryResult

```go
type DeliveryResult struct {
    outcome          TransportOutcome
    startedAt        *time.Time
    completedAt      *time.Time
    httpStatus       *int
    responseMetadata ResponseMetadata
    errorCategory    ErrorCategory
}

func NewDeliveryResult(
    outcome TransportOutcome,
    startedAt *time.Time,
    completedAt *time.Time,
    httpStatus *int,
    metadata ResponseMetadata,
    errorCategory ErrorCategory,
) (DeliveryResult, error)

func (r DeliveryResult) Outcome() TransportOutcome
func (r DeliveryResult) StartedAt() (time.Time, bool)
func (r DeliveryResult) CompletedAt() (time.Time, bool)
func (r DeliveryResult) HTTPStatus() (int, bool)
func (r DeliveryResult) ResponseMetadata() ResponseMetadata
func (r DeliveryResult) ErrorCategory() (ErrorCategory, bool)
```

Validation:

1. Outcome MUST be recognized.
2. HTTP status MUST be within the valid HTTP status range.
3. HTTP status MUST exist only when a response was received.
4. `HTTP_RESPONSE_RECEIVED` MUST include HTTP status.
5. `NOT_SENT` MUST NOT include HTTP status.
6. `OUTCOME_UNKNOWN` MUST NOT claim an HTTP response.
7. Completion MUST NOT precede start when both timestamps exist.
8. A completed delivery with available start timing MUST have consistent completion timing.
9. Absent timestamps MUST remain absent.
10. Error categories MUST belong to the defined safe classification.
11. Metadata MUST NOT contain unapproved response data.

The constructor MUST copy pointer inputs.

Accessors MUST NOT return internal pointers.

The adapter returns process-local `time.Time` values.

The Runner converts available timing information to run-relative monotonic nanoseconds.

No adapter retry is permitted.

Transport outcome and error category MUST remain separate concepts.

### 6.4 ErrorCategory

```go
type ErrorCategory string

const (
    ErrorConfigInvalid      ErrorCategory = "CONFIG_INVALID"
    ErrorPolicyDenied       ErrorCategory = "POLICY_DENIED"
    ErrorTransport          ErrorCategory = "TRANSPORT_ERROR"
    ErrorOracleUnavailable  ErrorCategory = "ORACLE_UNAVAILABLE"
    ErrorObservationInvalid ErrorCategory = "OBSERVATION_INVALID"
    ErrorScenario           ErrorCategory = "SCENARIO_ERROR"
    ErrorEvaluation         ErrorCategory = "EVALUATION_ERROR"
    ErrorReportEncoding     ErrorCategory = "REPORT_ENCODING_ERROR"
    ErrorArtifactOutput     ErrorCategory = "ARTIFACT_OUTPUT_ERROR"
    ErrorCancelled          ErrorCategory = "CANCELLED"
)
```

Raw internal error strings MUST NOT be exposed as evidence error categories.

## 7. Observation contracts

### 7.1 ObservationPhase

```go
type ObservationPhase string

const (
    ObservationInitial ObservationPhase = "INITIAL"
    ObservationFinal   ObservationPhase = "FINAL"
)
```

### 7.2 ObservationAcquisitionStatus

```go
type ObservationAcquisitionStatus string

const (
    ObservationAcquired ObservationAcquisitionStatus = "ACQUIRED"
    ObservationFailed   ObservationAcquisitionStatus = "ACQUISITION_ERROR"
)
```

### 7.3 ObservationRequest

```go
type ObservationRequest struct {
    runID    RunID
    suiteID  SuiteID
    targetID TargetID
    phase    ObservationPhase
    timeout  time.Duration
    maxBytes uint64
}

func NewObservationRequest(
    runID RunID,
    suiteID SuiteID,
    targetID TargetID,
    phase ObservationPhase,
    timeout time.Duration,
    maxBytes uint64,
) (ObservationRequest, error)
```

All fields are required.

Timeout and size limits MUST be positive and MUST NOT exceed effective run limits.

The object MUST be immutable.

### 7.4 Observation

```go
type Observation struct {
    targetID      TargetID
    oracleID      OracleID
    status        ObservationAcquisitionStatus
    state         JSONValue
    errorCategory ErrorCategory
    observedAt    time.Time
}

func NewAcquiredObservation(
    targetID TargetID,
    oracleID OracleID,
    state JSONValue,
    observedAt time.Time,
) (Observation, error)

func NewFailedObservation(
    targetID TargetID,
    oracleID OracleID,
    category ErrorCategory,
    observedAt time.Time,
) (Observation, error)

func (o Observation) TargetID() TargetID
func (o Observation) OracleID() (OracleID, bool)
func (o Observation) Status() ObservationAcquisitionStatus
func (o Observation) State() (JSONValue, bool)
func (o Observation) ErrorCategory() (ErrorCategory, bool)
func (o Observation) ObservedAt() time.Time
```

For successful acquisition:

- state MUST be valid, including explicit JSON `null`;
- error category MUST be absent;
- observation time MUST be available.

For acquisition failure:

- state MUST be invalid/absent;
- a safe error category MUST be present;
- failure MUST NOT be represented as an acquired empty state.

The object MUST be immutable.

The Oracle MUST NOT return mutable references to acquisition buffers.

### 7.5 Evidence projection

The safe evidence representation MUST be created separately from the full Observation.

The projection MUST follow Architecture §§12 and 15.

It MUST:

- contain only permitted state fields;
- preserve required structural information;
- apply canonical redaction markers where required;
- avoid exposing sensitive values;
- remain separate from Evaluator input.

The Evaluator receives the full validated Observation.

The Collector receives only the approved evidence representation.

Projection MUST NOT mutate the original Observation.

## 8. Invariant and execution models

### 8.1 InvariantOperator

```go
type InvariantOperator string

const (
    OperatorEQ     InvariantOperator = "eq"
    OperatorNEQ    InvariantOperator = "neq"
    OperatorGT     InvariantOperator = "gt"
    OperatorGTE    InvariantOperator = "gte"
    OperatorLT     InvariantOperator = "lt"
    OperatorLTE    InvariantOperator = "lte"
    OperatorExists InvariantOperator = "exists"
)
```

Comparison semantics MUST follow Architecture §13.

No implicit type coercion is permitted.

### 8.2 InvariantDefinition

```go
type InvariantDefinition struct {
    id          InvariantID
    targetID    TargetID
    observation ObservationPhase
    path        string
    operator    InvariantOperator
    expected    *JSONValue
}

func NewInvariantDefinition(
    id InvariantID,
    targetID TargetID,
    phase ObservationPhase,
    path string,
    operator InvariantOperator,
    expected *JSONValue,
) (InvariantDefinition, error)
```

Rules:

- all identifiers are required;
- observation phase is required;
- path MUST be a valid RFC 6901 JSON Pointer;
- operator MUST be recognized;
- comparison operators MUST have an expected value;
- `exists` MUST NOT require an expected value;
- expected pointer inputs MUST be copied.

An absent expected value MUST remain distinct from explicit JSON `null`.

### 8.3 InvariantResult

```go
type InvariantStatus string

const (
    InvariantPassed InvariantStatus = "PASS"
    InvariantFailed InvariantStatus = "FAIL"
    InvariantError  InvariantStatus = "ERROR"
)

type InvariantResult struct {
    invariantID   InvariantID
    status        InvariantStatus
    actual        *JSONValue
    expected      *JSONValue
    errorCategory ErrorCategory
}

func NewInvariantResult(
    id InvariantID,
    status InvariantStatus,
    actual *JSONValue,
    expected *JSONValue,
    category ErrorCategory,
) (InvariantResult, error)
```

PASS and FAIL MUST NOT contain an evaluation error category.

ERROR MUST contain a valid error category.

Unavailable or malformed observations MUST produce ERROR.

Missing values MUST NOT be converted to JSON `null`.

Pointer inputs MUST be copied.

### 8.4 ScenarioStatus

```go
type ScenarioStatus string

const (
    ScenarioPassed  ScenarioStatus = "PASSED"
    ScenarioFailed  ScenarioStatus = "FAILED"
    ScenarioError   ScenarioStatus = "ERROR"
    ScenarioSkipped ScenarioStatus = "SKIPPED"
)
```

### 8.5 ScenarioResult

```go
type ScenarioResult struct {
    scenarioID ScenarioID
    status     ScenarioStatus

    plannedAttempts         uint64
    materializedAttempts   uint64
    startedAttempts        uint64
    completedAttempts      uint64
    interruptedAttempts    uint64
    skippedAttempts        uint64
    unmaterializedAttempts uint64
}

func NewScenarioResult(
    scenarioID ScenarioID,
    status ScenarioStatus,
    planned uint64,
    materialized uint64,
    started uint64,
    completed uint64,
    interrupted uint64,
    skipped uint64,
    unmaterialized uint64,
) (ScenarioResult, error)
```

These are exactly the seven delivery counters defined in Architecture §15.2.

Invariant results MUST NOT be included in this counter set.

The Collector independently derives evidence summary counts.

### 8.6 ExperimentStatus

```go
type ExperimentStatus string

const (
    ExperimentPass  ExperimentStatus = "PASS"
    ExperimentFail  ExperimentStatus = "FAIL"
    ExperimentError ExperimentStatus = "ERROR"
)
```

The Runner owns experiment status.

Status MUST follow deterministic precedence rules in Architecture §14.

The Collector MUST validate the supplied experiment status according to the status rules in Architecture §14. Structural validity is a separate prerequisite for successful finalization.

### 8.7 ExecutionResult

```go
type ExecutionResult struct {
    runID           RunID
    status          ExperimentStatus
    scenarioResults []ScenarioResult
}

func NewExecutionResult(
    runID RunID,
    status ExperimentStatus,
    scenarios []ScenarioResult,
) (ExecutionResult, error)

func (r ExecutionResult) RunID() RunID
func (r ExecutionResult) Status() ExperimentStatus
func (r ExecutionResult) ScenarioResults() []ScenarioResult
```

Scenario results MUST be copied on construction and access.

The result MUST NOT claim PASS or FAIL when required evidence is structurally incomplete.

## 9. Evidence payload contracts

Package `internal/evidence` owns all evidence payload types.

### 9.1 EventType

```go
type EventType string

const (
    EventRunStarted          EventType = "RunStarted"
    EventScenarioPlanned     EventType = "ScenarioPlanned"
    EventScenarioStarted     EventType = "ScenarioStarted"
    EventObservationRecorded EventType = "ObservationRecorded"
    EventDeliverySkipped     EventType = "DeliverySkipped"
    EventDeliveryStarted     EventType = "DeliveryStarted"
    EventDeliveryCompleted   EventType = "DeliveryCompleted"
    EventDeliveryInterrupted EventType = "DeliveryInterrupted"
    EventScenarioCompleted   EventType = "ScenarioCompleted"
    EventInvariantEvaluated  EventType = "InvariantEvaluated"
    EventRunFinalized        EventType = "RunFinalized"
)
```

Every accepted payload MUST map to exactly one event type.

### 9.2 EventPayload

```go
type EventPayload interface {
    eventType() EventType
}
```

The marker method MUST be unexported.

The Collector MUST reject unsupported implementations.

All concrete payloads MUST have private fields, validated constructors and read-only accessors.

Payloads MUST NOT contain identifiers already carried by the Envelope.

### 9.3 EffectiveRunConfig

`EffectiveRunConfig` is an immutable evidence representation of the normalized effective configuration used for the run.

It MUST contain typed fields rather than arbitrary maps.

```go
type EffectiveRunConfig struct {
    limits       EffectiveLimits
    networkPolicy EffectiveNetworkPolicy
    execution    EffectiveExecutionConfig
}

type EffectiveLimits struct {
    runTimeoutNS          uint64
    connectionTimeoutNS uint64
    requestTimeoutNS      uint64
    observationTimeoutNS  uint64
    maxPayloadBytes       uint64
    maxResponseBytes      uint64
    maxObservationBytes   uint64
    maxEvents             uint64
    maxConcurrentRequests uint64
    maxRedirects uint64
    maxOracleOutputBytes uint64
    maxReportBytes uint64
}

type NetworkMode string

const (
    NetworkModeLocalOnly     NetworkMode = "local-only"
    NetworkModeExternalPublic NetworkMode = "external-public"
)

type EffectiveNetworkPolicy struct {
    mode      NetworkMode
    redirects bool
    proxies   bool
}

type EffectiveExecutionConfig struct {
    maxScenarios uint64
    maxAttempts  uint64
}
```

All fields MUST be private.

Constructors MUST validate positive limits and policy consistency.

The serialized configuration MUST contain effective values, not unresolved defaults.

The effective limits have distinct scopes:

- `maxResponseBytes` limits the HTTP response body received by an HTTP Adapter or HTTP Oracle.
- `maxObservationBytes` limits the normalized JSON state accepted as an Oracle observation.
- `maxOracleOutputBytes` limits the combined bytes captured from stdout and stderr of a CLI Oracle process. The limit MUST be enforced while reading output, not after buffering it. Exceeding the limit MUST terminate the process, reap the child process, and produce an Oracle execution error. The implementation MUST NOT retain output beyond the configured bound.

Secrets, credentials, authorization headers and sensitive configuration MUST NOT be included.

**Compatibility requirement:** before implementation, each field MUST be reconciled with the actual effective configuration contract in Architecture and Specification. A field not defined by those documents MUST NOT be silently introduced into runtime configuration.

### 9.4 RunStartedPayload

```go
type RunStartedPayload struct {
    suiteID       model.SuiteID
    suiteVersion  string
    suiteDigest   string
    binaryVersion string
    seed          uint64
    effective     EffectiveRunConfig
}
```

All fields are required.

The payload MUST own its configuration value.

### 9.5 ScenarioPlanEvidence

`ScenarioPlanEvidence` is the immutable evidence representation of the complete normalized `ScenarioPlan` accepted by the Runner.

```go
type ScenarioPlanEvidence struct {
    scenarioType      string
    events            []PlannedLogicalEvent
    steps             []PlannedStep
    concurrencyGroups []ConcurrencyGroup
    constraints       ScenarioConstraints
}

type PlannedLogicalEvent struct {
    eventID      model.EventID
    version      uint64
    logicalOrder uint64
    payload      model.JSONValue
}

type PlannedStep struct {
    scenarioStep uint64
    eventID      model.EventID
    targetID     model.TargetID
    order        uint64
}

type ConcurrencyGroup struct {
    groupID              string
    scenarioSteps        []uint64
    workerCount          uint64
    barrier              BarrierPlan
    minOverlapAttempts   uint64
    minOverlapDurationNS uint64
}

type BarrierPlan struct {
    participantCount uint64
    releaseTogether  bool
}

type ScenarioConstraints struct {
    maxDurationNS uint64
    maxDeliveries uint64
}
```

All fields MUST remain private. Constructors MUST validate inputs and establish independent ownership. Accessors MUST return defensive copies.

The logical event catalogue MUST preserve logical ordering, event identifiers, versions, and policy-safe payload evidence. Ordered plan steps MUST independently preserve delivery ordering and references to logical events. Multiple delivery steps MAY reference the same logical event.

Concurrent groups MUST preserve step membership, worker count, barrier requirements, and overlap thresholds. `minOverlapAttempts` MUST be at least 2. `minOverlapDurationNS` MUST be positive. Group size MUST be at least `minOverlapAttempts`.

Concurrency thresholds describe client-side HTTP-operation overlap and MUST NOT be interpreted as proof of simultaneous target-side handler execution.

The constructor MUST reject invalid event references, duplicate identifiers or ordering positions, invalid target references, invalid group membership, inconsistent barriers, missing overlap thresholds, and invalid execution constraints.

The representation MUST NOT contain runtime delivery IDs, runtime timestamps, evidence sequence numbers, resolved destination URLs, credentials, or secrets.

`ScenarioPlanEvidence` MUST represent the exact normalized plan accepted by the Runner and MUST NOT be modified after its `ScenarioPlanned` event has been appended.

The scenario ID MUST exist only in the Envelope.

The constructor MUST validate:
- supported scenario type;
- unique logical event identifiers;
- nonzero logical event versions;
- valid target identifiers;
- valid logical event ordering positions;
- valid plan step ordering positions;
- references to declared logical events;
- unique scenario-step identifiers;
- valid concurrency group membership;
- consistency between group membership, worker count, and barrier requirements;
- valid scenario-specific execution constraints.

Runtime execution results MUST NOT appear in the plan.

**Compatibility requirement:** every execution-affecting field in the authoritative normalized `ScenarioPlan` MUST be represented explicitly in `ScenarioPlanEvidence`. No authoritative plan field may be discarded or hidden in an arbitrary map.

### 9.6 ScenarioPlannedPayload

```go
type ScenarioPlannedPayload struct {
    effectiveParameters model.JSONValue
    plan                ScenarioPlanEvidence
}
```

The scenario ID is carried only by the Envelope.

The payload MUST NOT duplicate it.

### 9.7 ScenarioStartedPayload

```go
type ScenarioStartedPayload struct{}
```

Scenario identity is carried by the Envelope.

### 9.8 ObservationRecordedPayload

```go
type ObservationRecordedPayload struct {
    phase         model.ObservationPhase
    status        model.ObservationAcquisitionStatus
    oracleID      *model.OracleID
    safeState     *model.JSONValue
    errorCategory *model.ErrorCategory
    observationCompletedElapsedNS  uint64
    stateDigest   string
}
```

The safe state MUST be a separately generated evidence projection.

It MUST NOT be the full Observation.

Observation completion elapsed time MUST be present for both successful acquisition and acquisition failure.

For successful acquisition:

- safe state MUST be present;
- error category MUST be absent;

For acquisition failure:

- safe state MUST be absent;
- error category MUST be present;
- the failure MUST remain an explicit acquisition-error record.

The Runner derives observation completion elapsed time from `Observation.ObservedAt()` and the run origin using monotonic time.

The value MUST represent the acquisition-completion point, not Evidence Collector registration time.

Pointer inputs MUST be copied.

### 9.9 DeliverySkippedPayload

```go
type DeliverySkippedPayload struct {
    attemptNumber uint64
    scenarioStep  uint64
    skipReason    string
}
```

The reason MUST be a bounded controlled reason code.

Delivery and event IDs are carried by the Envelope.

### 9.10 DeliveryStartedPayload

```go
type DeliveryStartedPayload struct {
    attemptNumber             uint64
    scenarioStep              uint64
    runnerDispatchedElapsedNS uint64
}
```

Delivery and event IDs are carried by the Envelope.

### 9.11 DeliveryCompletedPayload

```go
type DeliveryCompletedPayload struct {
    transportOutcome      model.TransportOutcome
    adapterElapsedStartNS *uint64
    adapterElapsedEndNS   *uint64
    durationNS            *uint64
    httpStatus            *int
    responseMetadata      model.ResponseMetadata
    errorCategory         *model.ErrorCategory
}
```

The Runner MUST convert adapter-local timing into run-relative nanoseconds before appending evidence.

All pointer inputs MUST be copied.

Transport, HTTP status and timing consistency rules from §6.3 apply.

### 9.12 DeliveryInterruptedPayload

```go
type DeliveryInterruptedPayload struct {
    attemptNumber         uint64
    interruptionReason    string
    transportOutcome      model.TransportOutcome
    adapterElapsedStartNS *uint64
    adapterElapsedEndNS   *uint64
}
```

The interruption reason MUST be a bounded controlled reason code.

The payload MUST NOT contain `business_outcome_known`.

Unknown transport outcome MUST NOT be converted into proof of non-execution.

### 9.13 ScenarioCompletedPayload

```go
type OverlapMeasurement struct {
    groupID                  string
    maxSimultaneousAttempts  uint64
    qualifyingDurationNS    uint64
}

type ScenarioCompletedPayload struct {
    status model.ScenarioStatus

    plannedAttempts         uint64
    materializedAttempts   uint64
    startedAttempts        uint64
    completedAttempts      uint64
    interruptedAttempts    uint64
    skippedAttempts        uint64
    unmaterializedAttempts uint64

    overlapMeasurements []OverlapMeasurement
    unmetRequirements   []string
    errorCategory       *model.ErrorCategory
}
```

These seven values are a Runner-supplied control assertion.

The Collector MUST independently derive the counters from accepted evidence.

A mismatch MUST cause Append to fail without changing Collector state or sequence.

Caller-provided values MUST NOT override Collector-derived values.

Overlap measurements MUST identify a configured concurrency group by its group ID.

Each group ID MUST occur at most once in `overlapMeasurements`.

`maxSimultaneousAttempts` MUST be derived from valid client-side HTTP-operation intervals and MUST NOT exceed the configured group size.

`qualifyingDurationNS` MUST represent the longest contiguous monotonic interval during which the active operation count meets the configured minimum overlap threshold.

The Collector MUST validate overlap measurements against the corresponding normalized scenario plan.

`unmetRequirements` MUST contain safe, bounded requirement identifiers and MUST NOT contain raw target responses, credentials, or other sensitive data.

`errorCategory`, when present, MUST be a valid `model.ErrorCategory`.

For concurrency requirements:

- insufficient valid intervals MUST produce a concurrency requirement error;
- qualifying overlap below the configured threshold MUST produce a concurrency requirement error;
- either condition MUST set the scenario status to `ScenarioError`;
- the unmet requirement MUST be identified in `unmetRequirements`;
- the scenario error MUST NOT be converted into a business invariant failure;
- any supplied error category MUST be a valid `model.ErrorCategory`.


### 9.14 InvariantEvaluatedPayload

```go
type InvariantEvaluatedPayload struct {
    invariantID   model.InvariantID
    path          string
    operator      model.InvariantOperator
    result        model.InvariantStatus
    actual        *model.JSONValue
    expected      *model.JSONValue
    diagnostic    string
    errorCategory *model.ErrorCategory
}
```

Missing values MUST remain distinct from explicit `null`.

PASS and FAIL MUST NOT contain an error category.

ERROR MUST contain a valid evaluation error category.

The invariant ID MUST identify an invariant defined in the validated suite.

`path` MUST be a valid RFC 6901 JSON Pointer.

`operator` MUST be one of the operators defined by `model.InvariantOperator`.

`diagnostic` MUST be bounded and MUST NOT contain credentials, secrets, or unredacted sensitive data.

`actual` and `expected` MUST be included only when permitted by the active redaction policy.

The payload status MUST preserve the evaluator result without reinterpretation.

### 9.15 RunSummary

```go
type RunSummary struct {
    plannedAttempts         uint64 `json:"planned_attempts"`
    materializedAttempts   uint64 `json:"materialized_attempts"`
    startedAttempts        uint64 `json:"started_attempts"`
    completedAttempts      uint64 `json:"completed_attempts"`
    interruptedAttempts    uint64 `json:"interrupted_attempts"`
    skippedAttempts        uint64 `json:"skipped_attempts"`
    unmaterializedAttempts uint64 `json:"unmaterialized_attempts"`
}
```

These are exactly the seven counters defined by Architecture §15.2.

No invariant counters or unrelated counters may be added.

The Collector MUST derive every field.

### 9.16 RunFinalizedPayload

```go
type RunFinalizedPayload struct {
    experimentStatus model.ExperimentStatus `json:"experiment_status"`
    evidenceComplete  bool                  `json:"evidence_complete"`
    eventCount        uint64                `json:"event_count"`
    summary           RunSummary            `json:"summary"`
}
```

The Collector creates this payload during successful finalization.

Callers MUST NOT append it directly.

The Collector derives `evidenceComplete`, `eventCount` and `summary`.

## 10. Evidence Envelope

### 10.1 Serialized contract

The Envelope MUST contain:

```go
type EvidenceEvent struct {
    schemaVersion string
    sequence      uint64
    runID         model.RunID
    recordedAtUTC time.Time
    elapsedNS     uint64
    eventType     EventType
    scenarioID    *model.ScenarioID
    eventID       *model.EventID
    deliveryID    *model.DeliveryID
    payload       EventPayload
}
```

All fields MUST remain private.

JSON field names:

| Go field | JSON field |
|---|---|
| `schemaVersion` | `schema_version` |
| `sequence` | `sequence` |
| `runID` | `run_id` |
| `recordedAtUTC` | `recorded_at_utc` |
| `elapsedNS` | `elapsed_ns` |
| `eventType` | `event_type` |
| `scenarioID` | `scenario_id` |
| `eventID` | `event_id` |
| `deliveryID` | `delivery_id` |
| `payload` | `payload` |

Absent optional identifiers MUST be omitted, not serialized as `null`.

The Collector assigns sequence, UTC recording timestamp and run-relative elapsed time.

`elapsed_ns` MUST use monotonic elapsed time from the run origin.

It MUST NOT be calculated by subtracting wall-clock timestamps.

### 10.2 EnvelopeContext

```go
type EnvelopeContext struct {
    scenarioID *model.ScenarioID
    eventID    *model.EventID
    deliveryID *model.DeliveryID
}

func NewEnvelopeContext(
    scenarioID *model.ScenarioID,
    eventID *model.EventID,
    deliveryID *model.DeliveryID,
) EnvelopeContext
```

The constructor MUST copy all pointer inputs.

### 10.3 Identifier applicability

| Event type | `scenario_id` | `event_id` | `delivery_id` |
|---|---|---|---|
| RunStarted | Forbidden | Forbidden | Forbidden |
| ScenarioPlanned | Required | Forbidden | Forbidden |
| ScenarioStarted | Required | Forbidden | Forbidden |
| ObservationRecorded | Required | Forbidden | Forbidden |
| DeliverySkipped | Required | Required | Required |
| DeliveryStarted | Required | Required | Required |
| DeliveryCompleted | Required | Required | Required |
| DeliveryInterrupted | Required | Required | Required |
| ScenarioCompleted | Required | Forbidden | Forbidden |
| InvariantEvaluated | Required | Forbidden | Forbidden |
| RunFinalized | Forbidden | Forbidden | Forbidden |

The Collector MUST reject context inconsistent with this table.

It MUST additionally validate identity relationships against the accepted scenario plan and delivery lifecycle.

## 11. Append command and Collector

### 11.1 AppendCommand

```go
type AppendCommand struct {
    context EnvelopeContext
    payload EventPayload
}

func NewAppendCommand(
    context EnvelopeContext,
    payload EventPayload,
) (AppendCommand, error)
```

The constructor MUST:

- reject nil payloads;
- reject unsupported payload implementations;
- validate payload fields;
- copy optional identifier pointers;
- establish independent ownership of nested mutable data.

The command MUST NOT contain sequence or timestamps.

### 11.2 Collector API

```go
type Collector interface {
    Append(command AppendCommand) (uint64, error)
    Finalize(request FinalizationRequest) (Snapshot, error)
}
```

The concrete implementation is `EvidenceCollector`.

```go
type EvidenceCollector struct {
    // Private synchronized state.
}
```

### 11.3 Collector construction

```go
func NewCollector(
    runID model.RunID,
    runOrigin time.Time,
    clock func() time.Time,
) (*EvidenceCollector, error)
```

The composition root owns creation of the RunID and run origin.

The run origin MUST be captured exactly once at the beginning of the run using a `time.Time` value containing Go's monotonic clock reading.

The same origin MUST be supplied to the Collector.

The clock function MUST return process-local `time.Time` values containing a monotonic reading from the same clock domain.

The Collector MUST reject a missing run ID, zero origin or nil clock.

The Collector MUST NOT replace the supplied origin during the run.

Elapsed time MUST be calculated as:

```go
elapsed := clock().Sub(runOrigin)
```

Negative elapsed time MUST be rejected.

The first accepted evidence event MUST have sequence `1`.

### 11.4 Append algorithm

Append MUST execute atomically under the Collector append lock.

It MUST:

1. reject nil or unknown payloads;
2. derive event type from the concrete payload;
3. validate payload fields;
4. validate Envelope context applicability;
5. validate identifier consistency;
6. validate lifecycle transitions;
7. independently own the accepted representation;
8. assign the next sequence;
9. assign `recorded_at_utc`;
10. assign `elapsed_ns`;
11. append the event atomically.

A failed append MUST leave Collector state unchanged.

A failed append MUST NOT consume a sequence number.

### 11.5 Lifecycle validation

The Collector MUST validate:

- event IDs against the logical event catalogue;
- delivery IDs against delivery lifecycle;
- scenario IDs against planned scenarios;
- delivery-to-event relationships;
- delivery-to-scenario relationships;
- event ordering constraints;
- valid state transitions;
- absence of duplicate terminal transitions.

A reference to an unknown scenario, logical event or delivery attempt MUST be rejected.

## 12. Finalization

### 12.1 FinalizationRequest

```go
type FinalizationRequest struct {
    experimentStatus model.ExperimentStatus
}

func NewFinalizationRequest(
    status model.ExperimentStatus,
) (FinalizationRequest, error)
```

The request contains only Runner-derived experiment status.

It MUST NOT contain event count, evidence completeness, summary counters, final sequence, timestamp or caller-created `RunFinalizedPayload`.

### 12.2 Structural validity

Structural validity is a prerequisite for successful finalization.

A structurally invalid lifecycle MUST cause Finalize to return a typed error.

The Collector MUST NOT append `RunFinalized` or seal itself after such an error.

Structural invalidity includes:

- unfinished delivery transitions;
- unresolved delivery lifecycle;
- sequence discontinuity;
- missing mandatory lifecycle records;
- duplicate mandatory initial observation;
- duplicate mandatory final observation;
- scenario lifecycle not reaching a valid terminal state;
- invalid event-to-plan relationships.

An acquisition-error observation is a valid observation record. It is not equivalent to a missing observation record.

### 12.3 Evidence completeness

`evidence_complete` is a Collector-derived structural property.

For every successfully finalized run, `evidence_complete` MUST be `true`.

The Collector MUST establish evidence completeness only after all mandatory structural lifecycle requirements have passed.

The following rules apply:

1. Every validated scenario MUST have exactly one `ScenarioPlanned` event.
2. Every validated scenario MUST have exactly one valid terminal `ScenarioCompleted` event.
3. Every started delivery MUST have exactly one terminal delivery event.
4. Every skipped delivery MUST have a valid terminal skipped state.
5. No delivery may remain in `STARTED`.
6. All required initial and final observation records MUST exist exactly once.
7. Each required observation record MUST explicitly identify successful acquisition or acquisition failure.
8. All scenario counters MUST reconcile with the accepted delivery lifecycle.
9. All mandatory event ordering and identity constraints MUST be satisfied.

A recorded Oracle acquisition failure does not make evidence structurally incomplete. If both required observation records exist and all other structural requirements pass, the run may be finalized with `evidence_complete=true` and `experiment_status=ERROR`.

A missing mandatory evidence record or invalid lifecycle transition MUST cause `Finalize` to return a typed error without appending `RunFinalized` or sealing the Collector.

Consequently, `evidence_complete=false` is not a valid value in a successfully returned Snapshot.

The Collector MUST reject any attempt to finalize structurally invalid evidence. Retrying finalization with `experiment_status=ERROR` MUST NOT bypass structural validation.

The Runner owns experiment status. The Collector owns evidence completeness and derives it from accepted evidence.

### 12.4 Finalize algorithm

Under the append lock, Finalize MUST:

1. validate the request;
2. validate all scenario lifecycle requirements;
3. validate all delivery lifecycle requirements;
4. verify initial and final observation records;
5. verify sequence continuity;
6. verify absence of unfinished transitions;
7. derive all seven summary counts;
8. calculate event count as the current count plus one;
9. calculate evidence completeness;
10. validate experiment status according to Architecture §14;
11. construct RunFinalized;
12. assign its sequence;
13. assign its UTC timestamp;
14. assign its run-relative elapsed time;
15. append the final event;
16. seal the Collector;
17. return an immutable Snapshot.

The final event count MUST include `RunFinalized`.

It MUST equal:

- final sequence;
- snapshot event count.

Any failure before step 15 MUST leave evidence unchanged and Collector unsealed.

## 13. Snapshot and serialization

### 13.1 Snapshot

```go
type Snapshot struct {
    events         []EvidenceEvent
    finalization   EvidenceEvent
    evidenceDigest string
}
```

All fields MUST be private.

The Snapshot MUST be created only by successful Collector finalization.

### 13.2 Snapshot API

```go
func (s Snapshot) Events() []EvidenceEvent

func (s Snapshot) Finalization() EvidenceEvent

func (s Snapshot) EvidenceDigest() string

func (s Snapshot) CanonicalBytes() []byte
```

All returned slices and byte buffers MUST be defensive copies.

Returned evidence events MUST be immutable.

The snapshot MUST include `RunFinalized`.

The digest MUST be calculated from canonical evidence bytes.

### 13.3 Canonical serialization

Canonical serialization MUST follow Architecture §§15.8–15.9.

Requirements:

- deterministic UTF-8 JSON;
- object keys sorted lexicographically by UTF-8 bytes;
- array ordering preserved;
- absent optional fields omitted;
- timestamps normalized to the specified canonical representation;
- exact numeric rules applied;
- SHA-256 digest calculated from canonical bytes;
- `evidence_digest` excluded from its own digest input;
- all events, including `RunFinalized`, included.

JSON and Markdown reports MUST use the same Snapshot and evidence digest.

Report schema version MUST be `1.0.0`.

Canonical serialization MUST NOT depend on Go map iteration order, memory addresses, process-local timestamps or nondeterministic formatting.

## 14. Error and status ownership

| Responsibility | Owner |
|---|---|
| Experiment status | Runner |
| Invariant evaluation | Evaluator |
| Observation acquisition | Oracle |
| Transport observations | Adapter |
| Evidence sequence | Collector |
| Envelope timestamps | Collector |
| Summary counters | Collector |
| Evidence completeness | Collector |
| Finalization | Collector |
| Report representation | Report Encoder |
| Filesystem publication | Output Publisher |

No component may assume ownership of another component's derived values.

Raw implementation errors MUST be translated into safe error categories before becoming evidence.

## 15. Mandatory contract tests

### 15.1 Domain immutability

Tests MUST cover:

- constructor input mutation;
- accessor output mutation;
- nested JSON mutation;
- pointer mutation;
- slice mutation;
- map mutation;
- immutable value reuse across commands.

### 15.2 JSONValue

Tests MUST cover:

- exactly one JSON value;
- trailing data rejection;
- recursive duplicate-key rejection;
- explicit null;
- missing object member;
- nested arrays and objects;
- exact numeric equality;
- numeric token length boundary;
- significant digit boundary;
- exponent boundary;
- canonical representation;
- defensive copies;
- invalid zero value.

### 15.3 DeliveryResult

Tests MUST cover:

- every permitted transport outcome;
- invalid outcome;
- HTTP status absent/present combinations;
- invalid HTTP status;
- timestamp absent/present combinations;
- completion before start;
- pointer mutation;
- metadata mutation;
- error category validation;
- NOT_SENT proof requirements;
- unknown outcome handling.

### 15.4 Observation

Tests MUST cover:

- successful acquisition;
- acquisition error;
- missing state;
- explicit null;
- redacted evidence projection;
- full Observation unchanged by projection;
- Evaluator receiving full Observation;
- evidence containing only permitted projection;
- invalid acquisition status combinations.

### 15.5 Invariants

Tests MUST cover:

- all seven operators;
- missing property;
- explicit null;
- exact numeric comparison;
- no type coercion;
- malformed JSON Pointer;
- unavailable observation producing ERROR;
- malformed observation producing ERROR;
- expected value absent versus explicit null.

### 15.6 Evidence payloads

Tests MUST cover:

- every event type;
- invalid payload/type pairing;
- unknown payload implementation;
- invalid Envelope context;
- duplicate Envelope identifiers prohibited in payloads;
- input mutation after Append;
- nested pointer, slice and map mutation after Append;
- returned event mutation;
- sequence continuity;
- timestamp ownership;
- elapsed time ownership;
- lifecycle validation;
- mandatory observation records;
- delivery transition reconciliation;
- seven summary counter reconciliation;
- failed append leaving state unchanged.

### 15.7 Finalization

Tests MUST cover:

- valid finalization;
- invalid finalization;
- missing mandatory lifecycle record;
- unfinished delivery transition;
- unresolved worker lifecycle;
- duplicate mandatory observation;
- acquisition-error observation record;
- evidence completeness calculation;
- structural failure not bypassed by ERROR;
- no final event after failed finalization;
- no sealing after failed finalization;
- successful finalization always producing evidence_complete=true;
- acquisition-error observations allowing structurally complete finalization with ERROR;
- missing mandatory evidence causing finalization failure;
- structural failure not being bypassed by ERROR;
- invalid experiment status being rejected according to Architecture §14;
- final event count including RunFinalized;
- final sequence matching event count;
- immutable Snapshot.

### 15.8 Canonical serialization

Tests MUST cover:

- deterministic byte output;
- digest test vectors;
- object key ordering;
- array ordering;
- omitted optional fields;
- normalized timestamps;
- exact numeric handling;
- digest excluding itself;
- all events included in digest;
- JSON and Markdown digest consistency;
- independence from map iteration order.

## 16. Production contract acceptance

Before implementation, project review MUST verify:

1. every domain field against Specification and Architecture;
2. every Envelope field and optionality against Architecture §15.1;
3. every payload against Architecture §15.2;
4. all seven delivery counters against Architecture §15.2;
5. Collector finalization against Architecture §15.3;
6. canonical serialization against Architecture §§15.8–15.9;
7. immutability across ownership boundaries;
8. package boundaries against Architecture §§7–8;
9. `ScenarioPlanEvidence` against the authoritative normalized `ScenarioPlan`;
10. `EffectiveRunConfig` against the authoritative effective runtime configuration;
11. response metadata against the HTTP Adapter contract;
12. observation acquisition fields against the Oracle contract.

A mismatch MUST be corrected before implementation.

No implementation may silently reinterpret a contract.

Approval MUST be recorded separately from the status label `Production Contract`.
