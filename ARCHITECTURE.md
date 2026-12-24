# Event Reliability Kit — Architecture

**Project:** Event Reliability Kit (ERK)  
**Organization:** LOG-AI (`log-ai-ru`)  
**Repository:** `event-reliability-kit`  
**Document version:** 0.4.5
**Based on specification:** 0.2.0  
**Status:** Approved architecture
**Implementation language:** Go  
**Dependencies:** Go standard library only

---

## 1. Purpose and authority

This document defines the software architecture of Event Reliability Kit (ERK): its components, responsibilities, dependency direction, execution lifecycle, data flow, failure boundaries, and implementation constraints.

The normative product scope and externally observable requirements are defined in `SPECIFICATION.md`. This document explains how the implementation is organized to satisfy them.

If this document conflicts with the specification, the specification takes precedence. An implementation must not resolve a conflict by silently choosing one interpretation; the documents must first be reconciled.

This is an implementation architecture, not a claim that the design has been implemented, tested, or security-audited.

## 2. Architectural intent

ERK tests whether an event-processing application preserves declared business invariants when event deliveries are duplicated, reordered, retried after an uncertain acknowledgement, or processed concurrently.

The central architectural rule is:

> Delivery evidence and business-state evidence are separate. Neither may be substituted for the other.

An HTTP response describes what the client observed at the transport boundary. An Oracle observation describes the state exposed by a configured observation source. The Evaluator determines whether declared invariants hold in that observation. The final result must preserve the distinction between these facts.

ERK is deliberately a focused test utility. It is not a broker, queue, webhook relay, production monitor, workflow engine, or universal distributed-systems verification framework.

## 3. Architectural principles

1. **Explicit evidence:** every conclusion must be traceable to recorded execution evidence.
2. **No hidden behavior:** the runner does not add retries, reorder events, or alter scenario parameters.
3. **Independent responsibilities:** delivery, observation, evaluation, and reporting are separate operations.
4. **Honest uncertainty:** unknown outcomes remain unknown; timeouts are not interpreted as proof of commit or rollback.
5. **Validated input:** untrusted suite data is validated before execution capabilities are created.
6. **Security at the boundary:** network and process restrictions are enforced where the operation occurs, not only during configuration parsing.
7. **Bounded execution:** all externally influenced I/O, concurrency, data, and runtime are limited.
8. **Small abstractions:** interfaces are introduced only where they establish a real dependency boundary or enable deterministic testing.
9. **Reproducible inputs, not fictional determinism:** seeds and scenario plans can be reproduced; external timing and scheduler behavior cannot be promised to be identical.
10. **Evidence survives presentation failure:** inability to write a report must not rewrite the outcome of the experiment itself.

## 4. System context and trust boundaries

ERK interacts with four classes of input or system:

- **Operator:** chooses the suite, permissions, output location, and whether to run against an external target.
- **Suite:** declarative, untrusted input describing the experiment.
- **System Under Test (SUT):** receives event deliveries and may cause business side effects.
- **Observation source:** exposes application state to an Oracle.

The target and observation source may be hosted by the same application or infrastructure. “Independent Oracle” means independent observation path and responsibility, not necessarily a separate machine or an automatically trustworthy source.

An HTTP state endpoint implemented by the SUT can provide useful evidence, but it is still controlled by the SUT operator and may share its bugs, caches, authorization layer, or stale read model. ERK must document this limitation and must not describe every HTTP Oracle as an independent ground truth.

The operator is responsible for choosing an observation source appropriate to the invariant being tested. Where the observation endpoint merely repeats the target's own acknowledgement or cached response, it does not independently establish business state.

## 5. High-level architecture

Logical components:

1. CLI and composition root
2. Suite loader and validator
3. Execution configuration
4. Event generator
5. Scenario implementations
6. Execution runner
7. HTTP delivery adapter
8. State Oracle
9. Invariant evaluator
10. Evidence model and collector
11. Report encoders and output writer

These are logical responsibilities, not a requirement to create a package or interface for every box.

### 5.1 Data flow

```text
                         Operator
                            |
                            v
                     +-------------+
                     |     CLI     |
                     | composition |
                     |    root     |
                     +-------------+
                            |
                            v
                  +---------------------+
                  | Suite Loader /      |
                  | Validator           |
                  +---------------------+
                            |
                            v
                  Validated Execution Config
                            |
                            v
                     +-------------+
                     |   Runner    |
                     +-------------+
                       |         |
             baseline  |         | scenario plan
             observe   |         v
                       |    +-----------+
                       |    | Scenario  |
                       |    |           |
                       |    +-----------+
                       |         |
                       |         | delivery commands
                       |         v
                       |    +-----------+
                       |    | HTTP      |
                       |    | Adapter   |
                       |    +-----------+
                       |         |
                       |         v
                       |        SUT
                       |         |
                       v         |
                  +-----------+  |
                  |  Oracle   |<--+
                  +-----------+
                       |
                 observations
                       |
                       v
                  +-----------+
                  | Evaluator |
                  +-----------+
                       |
                       v
                +----------------+
                | Evidence Model |
                +----------------+
                       |
                       v
                +----------------+
                | Report Encoder |
                +----------------+
                       |
                       v
                  Output Writer
```

The diagram is conceptual. Initial and final Oracle observations are separate calls in the execution lifecycle. The scenario does not call the Oracle directly.

## 6. Repository and package organization

Proposed initial structure:

```text
event-reliability-kit/
├── cmd/
│   └── erk/
│       └── main.go
├── internal/
│   ├── model/              # transport-neutral domain types
│   ├── config/             # strict suite loading and validation
│   ├── generator/          # deterministic synthetic inputs
│   ├── scenarios/          # scenario plans and coordination
│   ├── runner/             # run lifecycle and orchestration
│   ├── adapter/
│   │   └── http/           # one-attempt HTTP delivery
│   ├── oracle/             # state observation implementations
│   ├── netpolicy/          # shared URL, DNS, IP and dial policy
│   ├── evaluator/          # pure invariant evaluation
│   ├── evidence/           # append-only run evidence collector
│   ├── report/             # JSON and Markdown encoders
│   └── output/             # safe artifact publication
├── examples/
│   └── vulnerable-vs-safe/
├── docs/
├── SPECIFICATION.md
├── ARCHITECTURE.md
├── README.md
├── README.ru.md
├── LICENSE
└── go.mod
```

These packages represent real ownership boundaries, not a requirement to create empty packages. In particular:

- `netpolicy` is shared by the HTTP Adapter and HTTP Oracle; neither may implement its own destination validation.
- `evidence` owns the concurrency-safe append-only collector and evidence sequence.
- `report` converts an immutable evidence snapshot into complete byte sequences; it does not write files.
- `output` publishes already encoded artifacts and reports persistence outcomes; it does not change experiment status.

A package is created only when it contains a coherent responsibility. The implementation must not introduce packages solely to match the diagram.

The Go module path is:

```text
github.com/log-ai-ru/event-reliability-kit
```

Source identifiers and comments are in English. Documentation is maintained in English and Russian.

## 7. Component responsibilities

### 7.1 `cmd/erk` — composition root

Responsibilities:

- parse CLI arguments;
- load operator-level security permissions;
- invoke suite loading and validation;
- construct concrete adapters, oracles, runner, evaluator, and reporters;
- propagate process cancellation;
- map execution and output outcomes to documented exit codes.

It must not contain scenario algorithms, HTTP request logic, or invariant evaluation.

The composition root is the only place that should know the concrete implementations needed to assemble a run.

### 7.2 `internal/config` — suite loading and validation

Responsibilities:

- read bounded suite input;
- parse JSON with unknown-field rejection;
- validate suite version and all fields;
- validate scenario and invariant definitions;
- validate configured resource limits;
- produce an execution configuration that cannot be mutated by scenario code.

Validation must finish before any target/oracle request or subprocess execution.

Configuration validation does not replace runtime security checks. A validated hostname can resolve differently later; a permitted URL can redirect; a process can exceed its output limit. Those controls remain at the operation boundary.

The suite must not contain arbitrary executable paths, shell commands, or unbounded resource settings.

### 7.3 `internal/model` — domain types

Contains transport-neutral domain types shared across components:

- logical event;
- delivery attempt;
- scenario identity and result;
- transport outcome;
- observation and Oracle status;
- invariant definition and result;
- execution result.

`internal/model` does not define evidence-record types, evidence envelopes, evidence sequences, or evidence snapshots. It also does not own report-format metadata. Those types belong to the packages that own their respective contracts: `internal/evidence` and `internal/report`.

Domain types must not import HTTP implementation packages or perform I/O.

Avoid a “god model” package containing unrelated mutable runtime services. Types belong here only when they represent stable concepts shared across boundaries.

### 7.4 `internal/generator`

Responsibilities:

- generate synthetic logical events;
- provide stable event identity within a run;
- generate scenario metadata and payloads;
- support explicit deterministic seeds;
- enforce generation limits.

The generator does not know target URLs, HTTP, retries, Oracle behavior, or business correctness.

A deterministic seed makes generated inputs reproducible for a fixed generator version. It does not promise identical timestamps, scheduling, or external-system behavior.

### 7.5 `internal/scenarios`

Each scenario defines an explicit experiment plan and scenario-specific coordination:

- `duplicate`;
- `out-of-order`;
- `ambiguous-ack`;
- `concurrent`.

A scenario may request delivery operations through a narrow runner-provided capability. It must not construct its own HTTP client, bypass network policy, perform hidden retries, read application state directly, or write reports.

Scenario logic defines *what should be attempted and in what order*. The runner and adapter define *how an authorized attempt is executed and recorded*.

Scenario-specific parameters must be validated before execution. Scenario execution must not mutate the validated suite.

### 7.6 `internal/runner`

The runner owns the run lifecycle:

- create run context and deadline;
- allocate run-scoped IDs and evidence collector;
- obtain the initial observation;
- execute scenario operations;
- enforce global limits and cancellation;
- obtain the final observation when the lifecycle permits;
- invoke invariant evaluation;
- derive the experiment result;
- return a completed execution result to the reporting stage.

The runner does not interpret HTTP status codes as business correctness and does not serialize JSON or Markdown.

The runner must not hide retries. Every attempt is an explicit scenario operation and an evidence record.

### 7.7 `internal/adapter/http`

Responsibilities:

- construct and send one authorized delivery attempt;
- use the supplied logical event and delivery identity;
- enforce destination policy at connection time;
- enforce timeouts and request/response limits;
- record request timing and transport outcome;
- return bounded, sanitized response metadata;
- close response bodies and release resources;
- honor cancellation.

The adapter does not retry, change event identity, inspect business state, or decide the overall result.

The adapter must preserve uncertainty. For example, if request bytes may have reached the server but no response was received, it records an uncertain transport outcome rather than `not processed`.

### 7.8 `internal/oracle`

The Oracle obtains application-state observations. It does not deliver events and does not evaluate invariants.

Initial MVP implementation: HTTP Oracle.

CLI Oracle is a separate, explicitly enabled capability. It must not be enabled merely because a suite requests it. Its executable allowlist and execution policy are operator-controlled and outside the suite. An allowlist is not an OS sandbox.

SQL Oracle is out of scope for the MVP.

An observation must carry enough metadata to establish:
- whether acquisition succeeded;
- when it was acquired;
- which configured Oracle produced it;
- whether the returned state passed structural validation.

Do not label a state snapshot as transactionally consistent unless the Oracle contract actually guarantees that property. If the source may be eventually consistent, that limitation must be visible in configuration, report metadata, and documentation.

### 7.9 `internal/evaluator`

Responsibilities:

- evaluate declared invariants against validated observations;
- resolve documented paths;
- apply strict type and comparison semantics;
- return one result per invariant.

The evaluator is pure with respect to external systems: no network, filesystem, or process operations. It does not mutate observations.

Unavailable or malformed observations are Oracle/execution errors, not ordinary invariant failures.

### 7.10 `internal/evidence` — evidence records and collector

`internal/evidence` owns evidence-record types, event envelopes, sequence assignment, lifecycle/transition validation, append-only collection, and immutable evidence snapshots. It records facts during execution; it is not a reporter and does not infer missing facts.

Evidence must preserve:
- one logical event to many delivery attempts;
- scenario-planned order and actual attempt order;
- transport observations;
- initial and final Oracle observations;
- invariant results;
- unknown or unavailable outcomes.

The collector must be run-scoped. Avoid package-level mutable global state.

### 7.11 `internal/report`

`internal/report` owns report-specific metadata and the JSON/Markdown report representations.

Responsibilities:

- encode the completed immutable evidence snapshot as JSON and Markdown;
- apply final output safety checks;
- enforce report size limits;
- write output through a separately controlled output stage.

JSON and Markdown must derive from the same evidence model. Formatting must not change the experiment result.

Report rendering must escape untrusted values appropriately. Markdown output must not permit target-controlled content to inject misleading headings, links, or raw HTML.

## 8. Dependency direction and component contracts

### 8.1 Dependency rules

- `model` imports no other ERK package.
- `generator` may depend on `model`.
- `scenarios` depends on `model` and a narrow runner-owned execution capability; it must not import concrete adapters, oracles, evidence storage, or reporters.
- `adapter/http` depends on `model` and `netpolicy`.
- `oracle` depends on `model` and `netpolicy` (and on the process policy only for the optional CLI implementation).
- `netpolicy` depends only on the Go standard library and configuration values supplied by the composition root.
- `evaluator` depends on `model` only.
- `evidence` owns evidence record types/validation and does not depend on adapters or scenarios.
- `report` consumes an immutable evidence snapshot and depends on `model`/`evidence` types, not on live execution components. Report-specific metadata and report-format types are owned by `report`, not `model` or `evidence`.
- `output` depends on report artifacts and filesystem APIs; it does not import the runner.
- `runner` composes the required consumer-facing capabilities.
- `cmd/erk` is the composition root.

No import cycle is permitted. Concrete implementations are wired only in `cmd/erk` or a narrowly scoped constructor invoked by it.

### 8.2 Interface placement

Interfaces are defined by the package that consumes the behavior. Use interfaces only where they isolate the runner from delivery/observation implementations or make a boundary independently testable. Do not create interfaces for simple data types, single-use helpers, or hypothetical transports.

### 8.3 Execution ownership and contracts

The following contracts are normative. Exact Go signatures may be refined in a design note, but ownership and observable behavior must not change.

**Scenario-to-runner contract**

A scenario planner produces a declarative `ScenarioPlan` containing ordered delivery steps and, where required, bounded concurrent groups/barrier requirements. The plan contains logical event references, target references, and scenario-step metadata; it does not contain runtime IDs or timestamps. The runner interprets the plan and creates each `DeliveryCommand`. It does not assign `delivery_id`, `attempt_number`, timestamps, or evidence sequence numbers. The runner allocates those values for every attempt. A retry is a new command referring to the same `event_id`; it always receives a new `delivery_id`. Scenario code does not create goroutines or execute delivery operations itself.

**Runner-to-adapter contract**

The runner submits exactly one attempt per adapter call. The adapter does not retry, mutate event identity, or write directly to the evidence collector. It returns a typed `DeliveryResult` containing the attempt's transport classification, start/end measurements, bounded response metadata, and a typed error where applicable.

**Delivery lifecycle ownership**

The runner owns the attempt lifecycle. Immediately before invoking the adapter, it appends `DeliveryStarted`; after the adapter returns, it appends exactly one terminal delivery record (`DeliveryCompleted` or `DeliveryInterrupted`). If cancellation or a prior fatal error prevents an already-planned attempt from being invoked, the runner appends `DeliverySkipped` with the `scenario_step`, `event_id`, allocated `delivery_id` and `attempt_number`, and a typed `skip_reason`. It does not fabricate a `DeliveryStarted` record. A step that was never part of the materialized plan has no delivery record.

The runner records dispatch time in `DeliveryStarted`. The adapter captures the actual client-operation start and completion using Go monotonic time and returns both as elapsed nanoseconds from the run's monotonic origin in `DeliveryResult`; the runner includes `adapter_elapsed_start_ns` and `adapter_elapsed_end_ns` in `DeliveryCompleted` (or in `DeliveryInterrupted` when available). `duration_ns` MUST equal end minus start when both are present. The event sequence records lifecycle order; adapter measurements, not the earlier runner dispatch timestamp or UTC wall clock, are the timing evidence used for overlap calculations. The monotonic clock readings are converted to run-relative durations while still in-process; serialized reports do not claim to preserve Go's process-local monotonic clock object.

**Runner-to-oracle contract**

The runner requests one observation with an explicit phase (`initial` or `final`). The Oracle returns either a validated observation or a typed acquisition/validation error. It does not evaluate invariants and does not turn an error into an empty state.

**Runner-to-evaluator contract**

The runner invokes the evaluator only with the observations required by the invariant contract. The evaluator is deterministic and performs no I/O. Missing required observations are a run-level evidence error, not an invariant `FAIL`.

**Evidence ownership**

Only the runner and its run-scoped workers append execution evidence. Adapters and oracles return facts; they do not mutate shared evidence. The evidence collector serializes concurrent appends under one lock, assigns the monotonically increasing sequence number, validates record transitions, and returns immutable snapshots.

**Concurrency ownership**

The runner owns the root context, cancellation function, start barrier, worker group, and wait group. A scenario may request bounded parallel work through runner capabilities but may not create untracked goroutines. On cancellation or fatal error, the runner cancels the shared child context, releases or aborts barrier waiters, waits for all owned workers, and only then finalizes the evidence snapshot.

**Error contract**

Errors retain their originating category and wrapped cause. The error taxonomy uses these stable categories: `CONFIG_INVALID`, `POLICY_DENIED`, `TRANSPORT_ERROR`, `ORACLE_UNAVAILABLE`, `OBSERVATION_INVALID`, `SCENARIO_ERROR`, `EVALUATION_ERROR`, `REPORT_ENCODING_ERROR`, `ARTIFACT_OUTPUT_ERROR`, and `CANCELLED`. A component must not translate an error from one category into another merely to simplify its caller. Concrete errors carry a safe diagnostic and the originating operation; they do not include credentials or unredacted response bodies. Go errors preserve causes and support `errors.Is`/`errors.As` matching.

### 8.4 Typed error and result boundaries

Transport errors are facts about an attempt, not automatic run failures. Oracle errors prevent reliable evaluation when the affected observation is required. Evaluator errors mean the invariant could not be evaluated reliably. Report/output errors occur after experiment finalization and remain artifact errors.

The runner is the only component that derives the experiment-level `PASS`, `FAIL`, or `ERROR` status. The reporter and output writer cannot revise it.

### 8.5 Consumer-facing contract signatures

The following Go-like signatures make the package boundary concrete. They are contract sketches; domain field definitions are governed by the evidence/model sections, and implementation must preserve these method semantics.

```go
type ScenarioPlanner interface {
    BuildPlan(input ScenarioInput) (ScenarioPlan, error)
}

type DeliveryPort interface {
    Deliver(ctx context.Context, attempt model.DeliveryAttempt) (model.DeliveryResult, error)
}

type ObservationPort interface {
    Observe(ctx context.Context, request model.ObservationRequest) (model.Observation, error)
}

type EvidenceCollector interface {
    Append(event evidence.Event) (sequence uint64, err error)
    Finalize(event evidence.RunFinalized) (evidence.Snapshot, error)
}

type InvariantEvaluator interface {
    Evaluate(input EvaluationInput) ([]model.InvariantResult, error)
}

type ReportEncoder interface {
    Encode(snapshot evidence.Snapshot, formats []ReportFormat) ([]Artifact, error)
}

type ArtifactPublisher interface {
    Publish(outputDir OutputDirectory, artifacts []Artifact) ArtifactResult
}
```

Contract semantics:

- `BuildPlan` is deterministic for the same validated input and does no I/O.
- `Deliver` performs exactly one attempt. A timeout after transmission may return a result with `OutcomeUnknown`; it must not claim the operation was not applied. A returned error is typed and does not erase any partial transport facts in the result.
- `Observe` performs one observation request and returns either a validated observation or a typed error.
- `Append` serializes one evidence append. `Finalize` atomically appends the unique `RunFinalized` record and seals the collector under the same lock; after it succeeds, all further appends fail. The collector calculates `event_count` as the pre-finalization record count plus one, assigns that same value as the `RunFinalized.sequence`, and returns an immutable snapshot. The caller cannot supply or override `event_count`.
- `Evaluate` performs no I/O and returns one result per declared invariant. It cannot access the Runner or Oracle.
- `Encode` is a pure transformation of one immutable snapshot; every requested format is fully encoded before publication starts.
- `Publish` applies the output-directory and no-overwrite policy and returns per-artifact outcomes. It cannot alter the experiment status.

The signatures intentionally avoid an interface for the Scenario execution itself: the Runner interprets a declarative plan and owns every goroutine, barrier, delivery call, and evidence append.

## 9. Domain identity and event model

A logical event and a delivery attempt are different entities.

The composition root creates `run_id` from 128 bits obtained from `crypto/rand`, encoded as 32 lowercase hexadecimal characters. The ID is not supplied by the suite. This restricted alphabet is also used when deriving artifact basenames. A collision is handled as an existing-output error; ERK never overwrites the colliding artifact.

- `event_id` identifies the business event and remains stable across retries/repeated deliveries.
- `delivery_id` identifies one transmission attempt and is unique within the run.
- `attempt_number` is descriptive sequence metadata, not a substitute for either ID.

The runner allocates or validates these identities. Adapters must not generate a new logical event ID or silently reuse a delivery ID.

Events are synthetic by default. A report should contain enough information to correlate attempts, but payload capture must follow the data-minimization policy. Where full payload is unnecessary, record a safe summary or digest rather than copying arbitrary application data into reports.

## 10. Execution lifecycle and state machine

A run has explicit phases:

```text
CREATED
  |
  v
VALIDATED
  |
  v
INITIAL_OBSERVATION
  |
  v
SCENARIO_EXECUTION
  |
  v
FINAL_OBSERVATION
  |
  v
INVARIANT_EVALUATION
  |
  v
EXECUTION_RESULT_FINALIZED
  |
  v
REPORT_ENCODING
  |
  v
OUTPUT_WRITING
```

A phase may terminate with an error. Cleanup and evidence finalization must still run where safe and possible.

### 10.1 Validation

No network request or process execution occurs before suite validation and operator permission checks complete.

### 10.2 Initial observation

The initial observation is mandatory for the MVP. It is not replaced with `{}`, `null`, or a fabricated empty baseline when unavailable.

### 10.3 Scenario execution

The runner executes only scenario-declared operations. It records planned order and actual start/completion times. Any materialized delivery step skipped due to cancellation or a prior fatal error is recorded with `DeliverySkipped`; non-delivery scenario work is represented in the terminal `ScenarioCompleted` summary. A step that was never materialized in the plan is not counted as a skipped delivery.

### 10.4 Final observation

The final observation is required for business-state evaluation. If scenario execution fails, the runner may still attempt the final observation when the run context and safety policy permit; the report must preserve the execution error and observation result independently.

### 10.5 Evaluation

The evaluator runs only when the observations required by the invariant contract are valid. Initial and final snapshots must not be conflated. Invariants that compare a delta or transition must explicitly declare that they require both observations.

### 10.6 Result finalization

The experiment result is finalized before report encoding and file writing. A later report-writing failure must not rewrite a valid experiment `PASS` into an experiment `ERROR`; it produces a separate artifact/output failure.

## 11. Scenario execution semantics

### 11.1 Duplicate

The scenario sends the same logical event more than once. Each attempt has a distinct delivery ID. Repetition count and ordering are explicit. The final state is evaluated against the suite's business invariants.

### 11.2 Out-of-order

The scenario defines logical sequence/version and a delivery order that differs from it. Both orders are recorded. The tool does not prescribe the SUT's handling strategy; the suite defines the expected final state.

### 11.3 Ambiguous acknowledgement

For the controlled demo, the fault point is server-side and occurs after the demo handler has committed its synthetic operation but before the acknowledgement is delivered. The demo must expose a deterministic way to trigger and record this point.

For arbitrary targets, a client timeout or connection close means only that the client did not obtain a reliable acknowledgement. It does not prove commit or rollback. Any retry is an explicit scenario operation. The report preserves the uncertainty.

### 11.4 Concurrent

The scenario uses a start barrier to release a configured group of attempts. For every attempt that enters the adapter, the adapter records a client-operation interval using Go monotonic time. The interval is half-open: `[start, end)`, where `start` is captured immediately before the HTTP operation begins and `end` immediately after it terminates. Wall-clock timestamps are for display/correlation only and MUST NOT be used for overlap calculations.

For two intervals A and B, their overlap duration is `max(0, min(A.end, B.end) - max(A.start, B.start))`. For a group, ERK evaluates the maximum number of intervals simultaneously active and the duration for which at least the configured number are simultaneously active. End events are processed before start events at an equal timestamp, consistent with half-open intervals. The qualifying duration is the longest contiguous monotonic-time span during which the active count is at least `min_overlap_attempts`.

The suite MUST specify `min_overlap_attempts` (integer >= 2) and `min_overlap_duration` (positive duration). The scenario passes its concurrency execution requirement only when at least `min_overlap_attempts` valid intervals overlap simultaneously for at least `min_overlap_duration`. No implicit default threshold is permitted; validation rejects an omitted or non-positive threshold. The configured concurrent group size must be >= `min_overlap_attempts`.

If an attempt fails, is cancelled, or is skipped before a valid adapter start is recorded, it contributes no interval. If fewer than `min_overlap_attempts` valid intervals remain, or any required interval lacks a valid monotonic start/end pair, the concurrency requirement is `ERROR` because the experiment lacks sufficient timing evidence. If enough valid intervals exist but the measured overlap is below the configured threshold, the concurrency requirement is also `ERROR`, not `FAIL`: ERK has not established the intended concurrent condition. A business invariant that is evaluated from valid Oracle observations may independently produce `FAIL`.

The evidence must distinguish: (1) goroutines were created; (2) client-side request intervals overlapped; and (3) target-side handler execution overlapped. ERK establishes (1) and (2) only. It cannot establish (3) without target-side instrumentation or an explicit demo hook. A barrier coordinates release; it does not guarantee simultaneous scheduling.

## 12. Oracle trust, consistency, and observation timing

The Oracle is independent in responsibility and access path from the delivery adapter. It is not automatically independent in truth.

Architecture and documentation must distinguish:
- **separate observation path:** the state is fetched through a distinct operation;
- **independent implementation:** the observation logic is not simply the delivery response;
- **independent source of truth:** the observation comes from a system or record whose correctness does not depend on the SUT's own reporting path.

The MVP guarantees only the first two when configured appropriately. It cannot guarantee the third for every user-provided HTTP endpoint.

An Oracle may return eventually consistent state. The suite must define whether one final observation is sufficient or whether a bounded observation policy is needed. Do not add implicit polling or retries. If bounded polling is later supported, it must be explicit in the suite, bounded by deadline/attempt count, and fully represented in evidence. The initial implementation should prefer one clearly timed final observation unless a concrete scenario requires otherwise.

## 13. Invariant evaluation boundary

The evaluator receives validated invariant definitions and validated observations. It performs no I/O, retries, coercion, or mutation.

### 13.1 JSON path syntax

Invariant paths use JSON Pointer (RFC 6901):

- the empty string addresses the complete JSON value;
- non-root paths begin with `/`;
- `~1` decodes to `/` and `~0` decodes to `~`;
- object member names are matched exactly;
- array indexes are non-negative decimal integers with no leading zero except `0`;
- `-` is not a valid array index for observation lookup;
- malformed escape sequences and invalid array indexes are rejected during suite validation or path evaluation as appropriate.

### 13.2 Missing, null, and type semantics

A missing path is a distinct internal state and is never represented as JSON `null`.

- `exists` passes when the path is present, including when its value is explicit `null`; it fails when the path is absent.
- For `eq`, `neq`, `gt`, `gte`, `lt`, and `lte`, a missing path is a failed invariant because there is no observed value to compare.
- JSON types are not coerced. A string containing digits is not a number; `true` is not `1`; `null` is not a missing value.
- For a present value of the wrong type, the comparison invariant is `FAIL`, not `ERROR`, because the observation is valid but does not satisfy the declared condition.
- An invalid operator or invalid expected-value type is a suite validation error before execution.

### 13.3 Exact numeric semantics

All JSON numbers are parsed without conversion through `float32` or `float64`. The JSON decoder uses `UseNumber` (or an equivalent exact lexical representation). Numeric comparisons operate on exact decimal values represented without binary floating-point rounding.

Consequences:
- `1`, `1.0`, and `1e0` are numerically equal;
- large integers remain exact;
- exponent notation is interpreted as a decimal value;
- numeric equality is mathematical equality, not string equality of the original token;
- values exceeding documented token, significant-digit, or exponent limits are rejected as invalid input rather than rounded or truncated.

The MVP resource limits for a JSON number are: at most 128 bytes in the original token, at most 100 significant decimal digits, and absolute exponent at most 1000. These limits apply to suite values and Oracle observations. The implementation may use `math/big` or an equivalent exact decimal parser; it must not silently fall back to floating point.

### 13.4 Equality semantics

`eq` and `neq` use recursive JSON structural equality:

- numbers compare by exact numeric value;
- strings compare by exact decoded string value;
- booleans and `null` compare only to the same JSON type/value;
- arrays compare element-by-element and are order-sensitive;
- objects compare by key/value membership and are independent of source key order;
- different JSON types are unequal.

`neq` is the inverse of `eq` for a present path. Missing-path behavior remains the rule in §13.2 and is not treated as an ordinary JSON value.

`gt`, `gte`, `lt`, and `lte` accept numeric operands only. They do not perform lexical string ordering or implicit conversion.

### 13.5 Duplicate JSON object keys

Suite JSON and Oracle state JSON must reject duplicate object member names at every nesting level. The standard `encoding/json` struct decoder's last-value-wins behavior is not an acceptable ambiguity policy. Input is scanned with a duplicate-key-aware token validation pass before typed decoding; typed decoding then uses `DisallowUnknownFields` where a fixed schema applies and `UseNumber` for arbitrary JSON values.

### 13.6 Evaluation outcomes

Each invariant yields:
- `PASS`: the condition was evaluated and satisfied;
- `FAIL`: the condition was evaluated against valid observed state and violated;
- `ERROR`: evaluation itself could not be performed reliably (for example, malformed observation structure or an internal evaluator failure).

Oracle acquisition failure is represented at the observation/run level and must not be fabricated as an invariant `FAIL`.

## 14. Result model and failure domains

ERK maintains independent result dimensions:

| Dimension | Question answered |
|---|---|
| Experiment status | Did the experiment produce sufficient evidence and satisfy required invariants? |
| Scenario status | Were the scenario's execution requirements met? |
| Transport outcome | What did the client observe for each delivery attempt? |
| Oracle status | Was a valid state observation obtained? |
| Invariant result | Did a specific declared condition hold? |
| Artifact status | Were requested reports encoded and published successfully? |

### 14.1 Scenario status and experiment status

Each scenario has one terminal status: `PASSED`, `FAILED`, `ERROR`, or `SKIPPED`. Its lifecycle is `PLANNED -> RUNNING -> one terminal status`; terminal states cannot transition again. The transition from `PLANNED` to `RUNNING` is evidenced by exactly one `ScenarioStarted` event carrying the `scenario_id`. `ScenarioCompleted` is emitted exactly once for every scenario in the validated run plan, including a scenario skipped before execution; a scenario skipped before execution has no `ScenarioStarted` event. `PASSED` means all declared execution preconditions and scenario-specific execution requirements were established from valid evidence. `FAILED` means valid, sufficient evidence positively demonstrates that a scenario-defined assertion was violated. `ERROR` means the scenario could not be executed or its requirements could not be determined reliably. `SKIPPED` means execution never began because an earlier run-level condition prevented it; it is not a successful outcome.

A delivery transport error is not, by itself, a scenario failure. It may be an expected part of a scenario (for example, an intentionally ambiguous acknowledgement), or it may make a requirement impossible to establish; the scenario definition determines which, and the evidence must preserve the transport fact. A concurrency group with too few valid intervals or overlap below its configured threshold is `ERROR`, because the intended concurrent condition was not established. A scenario may be `FAILED` only for an explicit scenario assertion whose violation is directly demonstrated; missing, skipped, malformed, or ambiguous evidence yields `ERROR` or `SKIPPED`, never `FAILED`.

Experiment status is derived from all required scenarios, observations, and invariants:

- `PASS`: every required scenario is `PASSED`, all required observations/evidence are valid and complete, and every required invariant passes.
- `FAIL`: required evidence is complete and valid, and at least one required invariant is demonstrably violated or a required scenario is `FAILED` on a positively established assertion.
- `ERROR`: any required scenario is `ERROR` or `SKIPPED`, required evidence/observations are unavailable or malformed, or an invariant cannot be evaluated reliably, unless a higher-priority `FAIL` is already established from complete valid evidence for the same run.

Deterministic precedence:
1. If complete, valid evidence establishes a required invariant failure or scenario assertion failure, experiment status is `FAIL`.
2. Otherwise, if any required evidence is incomplete/invalid, any required scenario is `ERROR`/`SKIPPED`, or any required invariant has an evaluation error, experiment status is `ERROR`.
3. Otherwise, experiment status is `PASS`.

This precedence preserves a proven failure even if a separate optional operation later errors, but an incomplete observation cannot be converted into a failure. Optional scenarios explicitly marked non-required do not determine experiment status; their status remains visible in the report.

### 14.2 Artifact status

Artifact status is separate from experiment status:

- `WRITTEN`: every requested artifact was published successfully.
- `PARTIAL`: at least one requested artifact was published and at least one was not.
- `FAILED`: no requested artifact was published successfully.
- `NOT_REQUESTED`: no report output was requested.

If the experiment passes but report publication fails, the experiment remains `PASS`; the CLI reports the artifact failure and returns the documented artifact/output exit code. The report writer must never mutate the finalized experiment result.

Exact numeric CLI exit codes are defined in the CLI contract. They preserve the distinction between experiment outcome and artifact outcome.

## 15. Evidence and report pipeline

The evidence model is the canonical, append-only record of a run. JSON and Markdown are encodings of one immutable evidence snapshot. The collector records facts; it does not infer missing facts or repair an incomplete run by inventing events.

### 15.1 Evidence event envelope

Every evidence record has a common envelope:

```text
EvidenceEvent
    schema_version
    sequence
    run_id
    kind
    recorded_at_utc
    elapsed_ns
    scenario_id?
    event_id?
    delivery_id?
    payload
```

Rules:

- `schema_version` versions the evidence event format independently of suite, binary, and report versions.
- `sequence` is a strictly increasing unsigned integer assigned by the collector while holding its append lock. It defines canonical record order.
- `recorded_at_utc` is a UTC wall-clock timestamp for external correlation.
- `elapsed_ns` is monotonic elapsed time from the run start, captured in-process; it is used for within-run duration/ordering analysis, not as a cross-machine clock.
- optional identity fields are present only when applicable.
- `payload` is a kind-specific typed structure. Arbitrary unvalidated `map[string]any` payloads are prohibited.

Timestamp order is not used as a substitute for `sequence`. Concurrent workers may obtain timestamps close together or append in a different order; the record sequence is the canonical evidence-log order, while adapter timing fields establish measured delivery intervals.

### 15.2 Required event kinds

The MVP evidence stream includes at least:

| Kind | Required content |
|---|---|
| `RunStarted` | `binary_version`, `suite_version`, `suite_digest`, `seed`, `effective_limits`, `started_at_utc` |
| `ScenarioPlanned` | `scenario_id`, `parameters` (complete validated, normalized, non-secret parameter object for this scenario), `planned_at_utc` |
| `ScenarioStarted` | `scenario_id`, `started_at_utc`, `elapsed_ns` |
| `ObservationRecorded` | `phase`, `oracle_id`, `status`, `observed_at_utc`, `safe_state` (required for every successful initial and final observation; may be a fully redacted safe marker), `state_digest` (optional digest of canonical raw observation), `error_category` when unavailable |
| `DeliverySkipped` | `event_id`, `delivery_id`, `attempt_number`, `scenario_step`, `skip_reason` (`CANCELLED`, `PRIOR_FATAL_ERROR`, or `DEPENDENCY_NOT_MET`), `recorded_at_utc`, `elapsed_ns` |
| `DeliveryStarted` | `event_id`, `delivery_id`, `attempt_number`, `scenario_step`, `runner_dispatched_at_utc`, `runner_elapsed_ns` |
| `DeliveryCompleted` | `delivery_id`, `transport_outcome`, `adapter_started_at_utc`, `adapter_completed_at_utc`, `adapter_elapsed_start_ns`, `adapter_elapsed_end_ns`, `duration_ns`, `http_status` when received, allowlisted response metadata, `error_category` |
| `DeliveryInterrupted` | `delivery_id`, `interruption_reason`, `transport_outcome`, `business_outcome_known` (boolean), `adapter_timing` when available |
| `ScenarioCompleted` | `scenario_id`, terminal `status` (`PASSED`, `FAILED`, `ERROR`, `SKIPPED`), `planned_attempts`, `started_attempts`, `completed_attempts`, `skipped_attempts`, overlap measurements when applicable, `unmet_requirements`, safe error category when applicable |
| `InvariantEvaluated` | `invariant_id`, `path`, `operator`, `result`, safe `diagnostic`; expected/actual values only when permitted by redaction policy |
| `RunFinalized` | `experiment_status`, `finalized_at_utc`, `evidence_complete`, `event_count`, summary counts |



**Oracle state and evidence separation:** the Oracle returns a validated full observation to the Runner/Evaluator in memory. The Evaluator receives that actual parsed state; it MUST NOT evaluate a digest or a report-redacted projection. Evidence/report storage is a separate, policy-controlled projection. For every successful `initial` AND `final` observation, `safe_state` is REQUIRED in the report so Specification §10 and §12 remain satisfied. If policy prohibits disclosure of every state field, `safe_state` MUST contain the canonical fully-redacted representation `{ "redacted": true, "reason": "POLICY_RESTRICTED" }`; this records that the observation was obtained without disclosing its contents. It MUST NOT be replaced with `{}`, `null`, or a fabricated empty baseline. This requirement applies equally to initial and final observations. If a required observation cannot be obtained, the run is `ERROR`; a redaction marker is not a substitute for a missing observation. `state_digest` is an optional cryptographic digest of a canonical serialization of the complete raw observation, computed before redaction. A digest supports integrity/correlation only and is never an evaluator input or a substitute for state values. If a required invariant depends on a value that is redacted from the report, the evaluator still uses the in-memory value and the report records the invariant result plus a redacted diagnostic; it MUST NOT reveal the raw value merely to make the report self-contained. Raw observations are not retained in the evidence snapshot by default. If the initial observation itself cannot be obtained, the run is `ERROR`; a redaction marker is not a substitute for a missing observation.

**Scenario parameter evidence:** before any scenario can start or be skipped, the Runner MUST append exactly one `ScenarioPlanned` event for every scenario in the validated run plan. Its `parameters` field contains the complete validated and normalized effective parameter object for that scenario, including applicable defaults and explicit values, using the same semantic values used by execution. The object MUST be self-contained and MUST NOT contain credentials, secret values, or secret-bearing references. The event is required even when the scenario is later skipped before execution. `suite_digest` remains useful for identifying the source suite but is not a substitute for this readable per-scenario evidence. `ScenarioStarted` and `ScenarioCompleted` refer to the same `scenario_id`; they do not redefine or replace the parameters captured by `ScenarioPlanned`. The report renders these planned parameters for every scenario, including skipped scenarios.

**Finalization count:** `RunFinalized.event_count` is the total number of evidence events in the finalized snapshot, INCLUDING the `RunFinalized` event itself. Since sequence numbers start at 1 without gaps, `event_count` equals the `sequence` assigned to `RunFinalized` and equals the final snapshot length. Per-kind summary counts also include `RunFinalized` in the total, with its own kind count equal to 1.

Additional event kinds may be introduced only through a versioned evidence-schema change. A `RunFinalized` record is appended once and is the final execution event. Artifact publication happens after it and is represented separately as CLI/artifact status; it does not mutate the finalized experiment evidence.

### 15.3 Collector state and concurrency

The collector is run-scoped and owned by the runner. It provides one serialized append operation:

1. validate the event kind and required identity fields;
2. validate lifecycle transitions (for example, one start and one terminal record per delivery ID);
3. assign the next sequence number;
4. append the immutable record;
5. return the assigned sequence.

The append lock protects sequence assignment, transition validation, and insertion as one critical section. Records are immutable after append. Readers receive a copied immutable snapshot only after the runner has stopped and joined all workers.

The collector enforces one of these delivery transitions per `delivery_id`: `PLANNED -> SKIPPED` (one `DeliverySkipped` and no start); `PLANNED -> STARTED -> COMPLETED`; or `PLANNED -> STARTED -> INTERRUPTED`. `DeliverySkipped` is terminal and MUST NOT be preceded or followed by `DeliveryStarted`, `DeliveryCompleted`, or `DeliveryInterrupted`. `DeliveryCompleted` and `DeliveryInterrupted` require exactly one preceding `DeliveryStarted`; exactly one terminal record is permitted. `scenario_step` is required on `DeliverySkipped` so the omitted planned work is attributable to a precise plan step. A `delivery_id` is allocated when the Runner materializes the attempt, before it can be skipped. A plan step that was never materialized has no `delivery_id` and is accounted for by scenario-level planned/unmaterialized counts, not a fabricated delivery event.

The collector validates scenario planning and transitions: every scenario in the validated run plan has exactly one preceding `ScenarioPlanned` event containing its complete validated, normalized, non-secret parameters. This event is required whether the scenario later runs or is skipped. Each scenario that begins execution has exactly one subsequent `ScenarioStarted` and exactly one `ScenarioCompleted`; a scenario skipped before execution has no `ScenarioStarted` and exactly one `ScenarioCompleted` with status `SKIPPED`. `ScenarioStarted` transitions that scenario from `PLANNED` to `RUNNING`; `ScenarioCompleted` transitions it from `RUNNING` to one terminal status (`PASSED`, `FAILED`, or `ERROR`), or from `PLANNED` to `SKIPPED`. All scenario events carry the `scenario_id`. `RunStarted` describes the run as a whole and MUST NOT carry a `scenario_id`. No scenario may start or complete twice or transition after completion. It rejects duplicate terminal records, completion/interruption without a start, reused delivery IDs, invalid run IDs, and any append after `RunFinalized`. `Finalize` calculates `event_count` as current event count plus one before appending `RunFinalized`, assigns that next sequence, appends the event, seals the collector, and returns a snapshot whose length equals `event_count`. It does not silently discard conflicting records.

### 15.4 Incomplete evidence

A run interrupted before `RunFinalized` is incomplete. ERK must not emit a normal completed report that implies finalization. If the process is forcibly terminated, in-memory evidence may be lost; the MVP does not promise crash-durable streaming evidence. This limitation must be documented. A future durable journal would be a separate feature with its own atomicity and recovery design.

### 15.5 Report generation

`internal/report` receives one immutable evidence snapshot and renders all requested formats from that same snapshot. It renders the complete requested outputs before publication begins.

Every generated report MUST expose a top-level `report_schema_version` in JSON and a clearly labelled `Report schema version` field in the Markdown report metadata. Both values MUST be identical for the same run and MUST use a quoted semantic-version string. The initial MVP report format version is `1.0.0`.

`report_schema_version` versions the externally consumed JSON/Markdown report structure and its field semantics. It is independent of the evidence event `schema_version`, suite version, ERK binary version, and this architecture document version. Changing the evidence event format does not automatically change the report schema if the rendered report contract remains compatible; changing the report structure or the meaning/requiredness of report fields requires an appropriate report schema version change. JSON and Markdown are two representations of the same report contract, not separately versioned schemas.

The JSON report MUST include `report_schema_version` in its top-level report metadata object. The Markdown report MUST include the same value in its leading metadata block, before the substantive report sections. Consumers MUST NOT infer the report schema version from the evidence schema version, suite version, binary version, filename, or document version.

The report encoder does not write files. `internal/output` owns filesystem publication. This boundary ensures serialization errors and filesystem errors remain distinguishable.

### 15.6 Redaction and data minimization

- Credentials, authorization headers, cookies, and secret values are never recorded.
- Header capture uses a positive allowlist.
- Response bodies and Oracle state are potentially sensitive.
- Redaction occurs before evidence persistence, not only during Markdown rendering.
- Payload capture is minimized; where full payload is unnecessary, use a safe summary or digest.
- Synthetic data is used in examples.
- Report size and individual field sizes are bounded.
- The operator is responsible for selecting an Oracle response safe to retain.

### 15.7 Safe rendering

Target-controlled strings are untrusted. Markdown output escapes them and does not render raw HTML or active links from untrusted content. JSON uses standard safe encoding. Report consumers must still treat reports as untrusted input.

### 15.8 Filesystem publication and overwrite policy

`internal/output` receives fully encoded artifact bytes and a validated run ID. It does not accept arbitrary relative paths or filenames from a suite.

The output directory is selected by the operator, must already exist, and must be operator-controlled. Before writing, ERK converts it to an absolute path, resolves symlinks to a canonical directory, verifies that the result is a directory, and uses only generated basenames derived from the validated run ID (for example, `<run-id>.json` and `<run-id>.md`). Nested paths, path separators, `.`/`..`, volume-qualified names, and user-supplied filenames are rejected. This prevents suite-controlled path traversal. The design does not claim protection against a hostile local process that can concurrently replace or mutate the operator's output directory; that directory is a trusted local boundary.

The MVP never overwrites an existing artifact. There is no implicit replace behavior and no `--force` mode. If the destination already exists, including as a symlink, publication fails for that artifact and the existing entry is left untouched.

For each artifact, publication follows this sequence:

1. Create a uniquely named temporary file inside the canonical output directory, with restrictive permissions (`0600` where supported).
2. Write the complete encoded byte sequence and enforce the configured maximum size.
3. Call `Sync` on the temporary file and close it; any write, sync, or close error aborts publication.
4. Publish the completed file using an atomic same-directory no-overwrite operation (`os.Link(tempPath, finalPath)`). Because the temporary file is in the destination directory, source and destination are on the same filesystem. The operation must fail if `finalPath` already exists.
5. Remove the temporary name. If cleanup fails after the final link exists, retain the valid final artifact and emit a cleanup warning.
6. Where the platform supports it, sync the containing directory to improve persistence of the new directory entry.

If the filesystem or platform does not support the required no-overwrite publication operation, ERK fails closed; it must not fall back to writing directly to the final filename or to an overwrite-capable rename. Tests must verify this behavior on every supported platform/filesystem class used in CI.

The guarantee is atomic visibility per artifact: readers see either no final file or the complete file, never a partially written final filename. File data is synced before publication. Directory-entry durability across sudden power loss is platform/filesystem-dependent and is not claimed uniformly; this limitation must be documented. Temporary files left by process termination may be cleaned by a later explicit cleanup operation, but must never be mistaken for completed reports.

### 15.9 JSON/Markdown consistency and partial publication

All requested formats are rendered completely from the same immutable evidence snapshot before the first artifact is published. The report builder computes one evidence digest and includes the same `report_schema_version`, run ID, evidence schema version, experiment status, and digest in every format.

Each file is published atomically and independently. A portable atomic transaction across two independent filenames is not assumed. If JSON publication succeeds and Markdown publication fails (or vice versa), the artifact result is `PARTIAL`; the successfully published file remains available and the CLI identifies exactly which artifact is missing. If neither is published, the result is `FAILED`. If both are published, the result is `WRITTEN`.

Artifact status is reported by the CLI/output result, not retroactively inserted into an already encoded report. This avoids the circular claim that a report can certify the success of its own publication.

## 16. HTTP network boundary

The HTTP Adapter and HTTP Oracle use the same `internal/netpolicy` implementation and the same restricted HTTP-client factory. Separate destination-validation implementations are prohibited because they can drift.

### 16.1 URL parsing and canonicalization

Only absolute `http` and `https` URLs are accepted. Before DNS or network activity, the policy parser rejects:

- missing host, opaque URLs, user information, fragments, control characters, raw backslashes, and malformed ports;
- percent-encoded hostnames and IPv6 zone identifiers;
- non-ASCII hostnames (the operator must provide an ASCII IDNA A-label/punycode hostname);
- ambiguous/non-canonical numeric IPv4 forms such as shortened, integer, octal, or hexadecimal forms (including hosts whose dot-separated labels are all decimal or `0x` hexadecimal numeric components);
- malformed IPv6 literals and invalid bracket syntax;
- unsupported schemes and scheme-relative references.

IP literals are parsed with `net/netip`; IPv4-mapped IPv6 addresses are unmapped before classification. DNS names are normalized to lowercase ASCII, with a single trailing root dot handled consistently. Host and port are validated separately. The HTTP `Host` header is derived from the validated URL; suite-provided overrides are not permitted.

The parser must not accept a URL and later reinterpret it differently at the dial boundary. The canonical parsed destination is the sole input to DNS resolution and dialing.

### 16.2 DNS resolution and address policy

For a DNS name, `net.Resolver.LookupNetIP` resolves the absolute hostname (trailing root dot) to avoid search-domain suffix expansion. The policy evaluates every returned address after `Unmap()` normalization.

If the answer set is empty, malformed, or contains any address prohibited by the active policy, the destination is rejected. ERK does not silently discard prohibited answers and select a public answer from the same mixed set. This fail-closed rule prevents resolver answer ordering from changing the security decision.

The network policy has two operator-visible modes. They are mutually exclusive; the implementation must not combine their allowlists:

| Mode | How selected | Permitted destination classes | Denied destination classes |
|---|---|---|---|
| `local-only` (default) | No external-network flag | IPv4/IPv6 loopback destinations only | Public non-loopback, private/internal, link-local, shared-address/CGNAT, multicast, unspecified, documentation, benchmarking, reserved, and metadata-service destinations |
| `external-public` | Explicit CLI flag `--allow-external` | Publicly routable unicast destinations only | Loopback, private/internal, link-local, shared-address/CGNAT, multicast, unspecified, documentation, benchmarking, reserved, and metadata-service destinations |

This is the normative interpretation of Specification §13.1: loopback targets are allowed by default; `--allow-external` permits public internet destinations only and explicitly does not permit loopback or private/internal destinations. The flag is an opt-in to public external targets, not a general network-access bypass. There is no MVP mode for private/internal destinations. Any future support requires a separate explicit permission, prominent warning, threat-model update, and Architecture Decision Record.

In `local-only` mode, loopback is allowed for normal local testing and the self-contained demo; it is not restricted to a special demo-only policy. In `external-public` mode, loopback is denied even when the URL uses `localhost` or a literal loopback address. Link-local, multicast, unspecified, reserved, documentation, benchmarking, shared-address/CGNAT, and metadata-service ranges remain denied in every mode. If a DNS answer set mixes permitted and prohibited addresses, the entire destination is rejected; ERK does not filter the prohibited answers and continue with the rest.

The classification table is centralized, versioned with the implementation, and covered by table-driven IPv4/IPv6 tests. The classifier must not rely on `net.IP.IsGlobalUnicast`, `netip.Addr.IsGlobalUnicast`, or `IsPrivate` as its sole security decision. The policy table explicitly includes, at minimum, IPv4 unspecified/current-network, RFC 1918 private, loopback, link-local, shared-address/CGNAT, protocol-assignment, documentation, benchmarking, multicast, limited-broadcast, and reserved ranges; IPv6 unspecified, loopback, ULA, link-local, multicast, documentation, and other IANA special-purpose ranges; and cloud/container metadata destinations. Metadata destinations remain denied in all modes.

The implementation maintains a reviewed, explicit CIDR table based on the IANA IPv4 and IPv6 Special-Purpose Address Registries. A registry update is a security-relevant code change with tests and release notes. The table must not be fetched dynamically at run time.

### 16.3 Connection-time pinning

The custom `DialContext` performs the following operation for every new TCP connection:

1. receives the validated hostname and port from `http.Transport`;
2. resolves the hostname using the policy resolver (or parses the already validated IP literal);
3. validates the complete answer set against the active destination policy;
4. chooses one address from that validated set;
5. dials the numeric IP using `net.Dialer` and `net.JoinHostPort` — it does not pass the hostname to a second resolver;
6. parses `conn.RemoteAddr()` and verifies that the actual peer IP equals the selected, validated IP after IPv4-mapped normalization;
7. closes and rejects the connection if the peer does not match.

If an address fails to connect, the dialer may try another address only from the same validated answer set. It must not perform an unvalidated second lookup as a fallback. Every subsequent new connection repeats resolution and validation, preventing a prior DNS decision from being treated as permanently valid.

### 16.4 `http.Transport` construction

The restricted client is constructed explicitly; `http.DefaultClient` and `http.DefaultTransport` are not used.

Required transport policy:

- `Proxy: nil` — environment variables such as `HTTP_PROXY`, `HTTPS_PROXY`, `ALL_PROXY`, and `NO_PROXY` cannot redirect requests around the destination policy;
- custom `DialContext` — performs resolution, IP classification, numeric dialing, and peer verification described above;
- `DisableKeepAlives: true`, `MaxIdleConns: 0`, and `MaxIdleConnsPerHost: 0` — no connection is reused across requests; every request gets a new policy-checked connection in the MVP;
- HTTP/2 is disabled for the initial implementation (`ForceAttemptHTTP2: false` and an explicitly empty `TLSNextProto` map) to avoid connection coalescing and keep the connection model narrow and auditable;
- `DialTLSContext` remains unset so `http.Transport` performs the TLS handshake using the original request hostname;
- `TLSClientConfig` sets `MinVersion: tls.VersionTLS12`, leaves `ServerName` empty for URL-hostname derivation, uses system roots, and never sets `InsecureSkipVerify`;
- `DisableCompression: true` prevents transparent decompression from bypassing response-size accounting;
- `MaxResponseHeaderBytes`, `ResponseHeaderTimeout`, `TLSHandshakeTimeout`, `ExpectContinueTimeout`, and `MaxConnsPerHost` are explicitly bounded;
- the client has no cookie jar and uses request contexts for total deadlines;
- `CloseIdleConnections` is called when the client/run is closed, even though keep-alive reuse is disabled.

The implementation must not later enable connection pooling, HTTP/2, proxy support, or custom TLS dialing without a reviewed architecture decision and new security tests.

### 16.5 TLS and SNI

TLS verification remains enabled. `InsecureSkipVerify` must never be set. The TLS configuration uses the system root CA pool unless a separately designed, explicit custom-CA feature is approved. A minimum TLS version of 1.2 is required.

`tls.Config.ServerName` is left empty for ordinary URL-based requests so `net/http` derives certificate hostname verification and SNI from the original URL hostname, not from the pinned numeric IP used by `DialContext`. The custom dialer must return a raw TCP connection and must not perform TLS itself. Tests must prove that an HTTPS request to a DNS hostname dials the pinned IP while sending the expected hostname as SNI and verifying the certificate against that hostname.

### 16.6 Redirects and response handling

Redirect following is disabled (`CheckRedirect` returns `http.ErrUseLastResponse`). A 3xx response is recorded as the response to the original request; ERK does not automatically contact the `Location` destination. If redirect support is ever introduced, each hop must be parsed, canonicalized, resolved, and checked through the same policy before a new connection.

Response bodies are read through a strict `max+1` limit; oversized bodies are rejected and closed. Automatic decompression is disabled unless compressed and decompressed size limits are both explicitly enforced. Request bodies are bounded before transmission. Response headers are allowlisted before evidence capture.

### 16.7 Required security tests

Tests must cover proxy environment variables, custom proxy variables, mixed public/private DNS answers, DNS rebinding between separate connections, actual peer mismatch, IPv4/IPv6/mapped IPv6, numeric alternate IP forms, userinfo, backslashes, encoded hosts, zone identifiers, malformed ports, redirects to prohibited ranges, TLS hostname verification, SNI preservation, oversized bodies, and connection reuse being disabled.

The exact Go implementation must be reviewed against the selected Go toolchain's `net/http` behavior before external-target support is declared ready. These controls reduce SSRF risk; they are not a claim of a formally verified network sandbox.

## 17. Process execution boundary

CLI Oracle is optional and disabled by default. Its executable allowlist and execution policy are operator-controlled and cannot be supplied or widened by a suite.

If included:

- use `exec.CommandContext` with executable and arguments as separate values;
- never invoke a shell or construct a shell command string;
- resolve the configured executable to an approved absolute path before execution;
- use a fixed allowlist and controlled environment/working directory;
- bound execution duration, stdout, stderr, and invocation count;
- terminate and reap the child process on cancellation;
- record exit status and bounded output only after redaction;
- document that an allowlist is not an operating-system sandbox.

If these controls cannot be implemented and tested without weakening the core product, CLI Oracle is deferred from v1.0.0. A weaker convenience implementation is not acceptable.

## 18. Resource lifecycle and cancellation

A run has one root context, one deadline, and one runner-owned worker group. Child operations derive from that context.

The runner owns:
- the root `context.Context` and cancellation function;
- the concurrent scenario start barrier;
- worker creation and `sync.WaitGroup` lifecycle;
- cancellation propagation;
- worker joining before evidence finalization;
- the run-scoped evidence collector.

Scenarios do not launch untracked goroutines. Adapters and Oracles do not retain work after their call returns. Every goroutine started by ERK has a documented owner and termination path.

On cancellation or a fatal execution error, the runner cancels the shared child context, releases or aborts blocked barrier participants, waits for all owned workers, records terminal/interrupted outcomes for started attempts, and only then attempts final observation/finalization where the remaining deadline and safety policy permit.

Every operation has bounded:
- request and response bytes;
- event and delivery counts;
- concurrency;
- wall-clock duration;
- Oracle output;
- subprocess output and duration, if enabled;
- report size.

Limits are enforced both during suite validation and at runtime. Validation alone cannot protect against an oversized server response or subprocess output. Cancellation does not imply that a request was not processed; an in-flight attempt may have an unknown business outcome.

## 19. CLI architecture

The CLI is the public interface and composition root.

Proposed commands:
- `erk validate`
- `erk run`
- `erk list`
- `erk describe`
- `erk version`

`validate` parses and validates without contacting the target or Oracle and without executing a process.

`run` executes a validated suite with explicit operator permissions, limits, seed, and output configuration. Its network permission flag is:

- `--allow-external`: switches from the default `local-only` policy (loopback only) to `external-public` (publicly routable destinations only). It does not permit loopback, private/internal, link-local, shared-address/CGNAT, multicast, unspecified, reserved, documentation, benchmarking, or metadata-service destinations. Without this flag, loopback remains allowed and all non-loopback destinations are denied.

The flag applies equally to the target adapter and HTTP Oracle. It cannot be set by `suite.json`; it is an operator-side CLI permission. A suite cannot weaken or override the effective network policy.

`list` and `describe` expose supported scenario semantics, not hidden implementation details.

Exit codes must distinguish at least:
- successful experiment and successful artifact output;
- invariant/scenario failure;
- execution error;
- invalid suite;
- CLI usage error;
- report/output error.

Numeric values and precedence are specified in the CLI contract before implementation.

## 20. Demonstration architecture

`examples/vulnerable-vs-safe/` contains minimal local HTTP handlers:
- intentionally vulnerable implementation(s);
- corrected implementation(s);
- synthetic data;
- suite files;
- controlled post-commit acknowledgement fault injection;
- instructions to execute the scenarios.

The demo must run without Docker, databases, brokers, cloud services, or external network access.

Do not force one handler to be “vulnerable” to every scenario if that makes the example artificial. Each defect should be isolated and explained. The safe implementation demonstrates the selected invariants; it is not a universal proof of correctness.

The demo must bind to loopback and must not expose internal LOG-AI systems, topology, or production data.

## 21. Testing architecture

Testing is organized around the architecture's trust and ownership boundaries.

### 21.1 Unit and contract tests

- event/delivery identity allocation and uniqueness;
- strict suite parsing, duplicate-key rejection, and resource limits;
- deterministic generation;
- evidence envelope validation and monotonically increasing sequence;
- valid/invalid evidence lifecycle transitions, including `DeliverySkipped` without `DeliveryStarted`, rejection of any later start/completion/interruption for a skipped ID, and rejection of duplicate terminal records;
- scenario lifecycle tests for `PLANNED -> RUNNING -> PASSED|FAILED|ERROR`, `PLANNED -> SKIPPED`, and rejection of duplicate/late completion;
- `RunFinalized.event_count` includes the finalization event and equals both its sequence number and final snapshot length;
- concurrent append race tests;
- invariant path and comparison semantics;
- experiment status precedence;
- report encoding, redaction, and output-status derivation.

### 21.2 Scenario and runner tests

- duplicate attempts retain `event_id` and receive unique `delivery_id` values;
- out-of-order scenarios preserve planned and actual order;
- ambiguous ACK distinguishes controlled post-commit fault injection from unknown external outcome;
- concurrent scenario uses a barrier and records measured client-operation intervals;
- overlap algorithm tests half-open boundary equality, simultaneous start/end ordering, maximum simultaneous count, exact duration threshold, and the case where attempts fail or are cancelled before measurement;
- a concurrency group below its required attempt-count or duration threshold produces scenario `ERROR`, not a false `PASS` or an inferred business `FAIL`;
- cancellation releases barrier waiters and joins every owned worker;
- no evidence append occurs after `RunFinalized`;
- missing initial/final observation produces `ERROR`;
- one started delivery has exactly one terminal record.

### 21.3 Network-policy and HTTP tests

- `Proxy:nil` ignores environment proxy settings;
- DNS resolution is performed for each new connection;
- mixed allowed/prohibited answer sets fail closed;
- DNS rebinding across connections is revalidated;
- dial uses the validated numeric IP and verifies `RemoteAddr`;
- IPv4, IPv6, IPv4-mapped IPv6, and unusual numeric URL forms;
- userinfo, backslashes, encoded hosts, zones, malformed ports, and invalid schemes;
- redirects do not follow and cannot reach a prohibited destination;
- HTTPS SNI and certificate hostname validation use the URL hostname;
- TLS verification cannot be disabled through suite input;
- keep-alive reuse and HTTP/2 are disabled in the MVP;
- request/response body and header limits;
- cancellation and cleanup.

### 21.4 Oracle and evaluator tests

- valid, unavailable, malformed, and oversized observations;
- observation phase and source identity are retained;
- Evaluator receives the full validated in-memory Oracle state; Evidence/Report receives only the approved redacted projection and optional digest, and never substitutes the digest for evaluator input;
- eventually consistent source limitations are not hidden;
- missing JSON path differs from explicit `null`;
- numeric comparisons are exact and do not pass through `float64`;
- array order and object key order semantics;
- type mismatch behavior;
- CLI allowlist, timeout, output bounds, environment, and cancellation if CLI Oracle is included.

### 21.5 Output publication tests

- existing destination is never overwritten by default;
- temporary file is created in the destination directory;
- file is fully written and synced before publication;
- final publication is atomic per artifact and fails closed if the platform/filesystem does not support the required no-overwrite operation;
- path traversal and filename separators are rejected;
- symlinked output directory handling follows the documented policy;
- interrupted writes do not expose a partially written final filename;
- JSON and Markdown are rendered from the same snapshot and share `report_schema_version`, run ID, evidence schema version, and status;
- second-artifact failure produces `PARTIAL`, not a false `WRITTEN` result;
- output failure does not change experiment status.

### 21.6 End-to-end tests

Run the full lifecycle against vulnerable and safe local demo handlers. Establish that vulnerable behavior produces the expected invariant failures, safe behavior satisfies the selected invariants, insufficient evidence produces `ERROR`, and transport/business/artifact outcomes remain separate.

Required checks:

```bash
go test ./...
go test -race ./...
go vet ./...
```

CI must test every declared supported OS/architecture combination where GitHub-hosted or equivalent runners are available. Cross-compilation alone is not runtime testing. Security tests reduce risk but do not prove absence of vulnerabilities.

## 22. Reproducibility and determinism

ERK promises reproducible inputs and explicit evidence, not deterministic behavior of an external system.

The run record includes:
- suite content/version;
- ERK version;
- generator version or compatibility identifier;
- seed;
- scenario parameters;
- effective limits;
- event and delivery identities;
- observed attempt timings;
- Oracle observations;
- invariant results.

A repeat run may differ because of scheduler timing, target load, external dependencies, and eventual consistency. Documentation must say so clearly.

## 23. Go implementation constraints and platform policy

The module uses the Go standard library only and the module path `github.com/log-ai-ru/event-reliability-kit`.

### 23.1 Go version policy

The minimum supported Go version is **Go 1.26**. CI tests the latest available patch release in both supported Go release lines: Go 1.26 and Go 1.27. As checked on 2026-12-23, the official release history lists Go 1.27.5 and Go 1.26.12 as current patch releases. The Go toolchain's upstream policy supports a major release until two newer major releases exist; ERK follows the two newest supported release lines and updates its CI toolchains to current security patches. See the official [Go release history](https://go.dev/doc/devel/release).

The `go` directive in `go.mod` is `1.26`. Patch versions are selected by CI/release automation and are not encoded as the module language version. Before each release, maintainers verify the current supported Go lines and update the matrix. A minimum-version increase requires a documented decision and release note.

### 23.2 Supported release platforms

The initial v1.0.0 support matrix is:

| OS | Architecture | v1.0.0 target |
|---|---|---|
| Linux | amd64 | runtime CI required before support claim |
| Linux | arm64 | runtime CI required before support claim |
| macOS | arm64 | runtime CI required before support claim |
| macOS | amd64 | runtime CI required before support claim |
| Windows | amd64 | runtime CI required before support claim |

A platform is not declared supported until its build and runtime test jobs pass. Cross-compilation is supplemental and does not satisfy the runtime-test requirement. If a CI runner for a listed platform is unavailable, the support claim must be narrowed rather than inferred.

### 23.3 Implementation constraints

- Use `context.Context` for cancellation.
- Avoid global mutable execution state.
- Bound all I/O and output.
- Handle goroutine ownership and cleanup explicitly.
- Preserve typed error context across package boundaries.
- Use `json.Decoder.UseNumber` or an equivalent exact-number representation for suite values and Oracle state.
- Do not decode invariant numbers through `float64`; implement exact decimal comparison as specified in §13.
- Reject duplicate JSON object keys in suite input and Oracle observations, including nested objects.
- Use explicit resource ownership and close all response bodies/files.
- Do not weaken TLS verification or network policy for test convenience.

## 24. Decisions required before implementation

The following decisions are now fixed at architecture level:

1. `delivery_id` and attempt number are allocated by the Runner, not Scenario or Adapter.
2. Runner owns delivery lifecycle records, cancellation, worker joining, and evidence finalization.
3. Evidence is an append-only, run-scoped event stream with a common versioned envelope, collector-assigned sequence, typed payloads, `DeliverySkipped`, explicit delivery/scenario transitions, defined finalization count semantics, and validated lifecycle transitions.
4. The collector serializes concurrent appends; records become immutable after append; snapshots are taken only after workers are joined.
5. `netpolicy` is a shared package used by both HTTP Adapter and HTTP Oracle.
6. The HTTP client disables environment proxies, keep-alive reuse, redirects, and HTTP/2 in the MVP; it uses a custom IP-pinning `DialContext` and standard TLS verification with URL-hostname SNI.
7. JSON decoding preserves exact numbers; numeric comparisons use exact decimal semantics; missing paths differ from explicit `null`.
8. Report encoding and filesystem publication are separate. Each artifact is atomically published without overwriting an existing destination; JSON/Markdown pair publication may be partial and is reported as such.
9. Minimum Go version is 1.26; CI covers Go 1.26 and 1.27.
10. Initial platform support targets Linux amd64/arm64, macOS arm64/amd64, and Windows amd64, subject to passing runtime CI jobs.

The following detailed contracts must be completed in focused design notes before the corresponding code is written:

- concrete Go struct declarations, JSON tags, and field-level optionality for the contract types in §8.5 and the evidence payloads;
- exact IP classification table and custom `DialContext` implementation review;
- exact output-directory trust model and platform-specific atomic-publication tests;
- exact JSON Pointer implementation tests and numeric parser boundary tests.

These remaining details are implementation specifications within the approved architecture, not permission to change ownership or weaken the guarantees above. Any change to a fixed decision requires a new Architecture Decision Record and a corresponding update to this document.

## 25. Implementation sequence

1. Confirm that SPECIFICATION.md and ARCHITECTURE.md are approved and mutually consistent.
2. Define domain types, suite schema, JSON Pointer semantics, exact numeric semantics, and typed error taxonomy.
3. Implement strict suite validation, duplicate-key rejection, and `erk validate`.
4. Implement `internal/evidence`: event envelope, typed payloads, sequence assignment, transition validation, immutable snapshots, and race tests.
5. Implement deterministic event generation and Runner-owned identity allocation.
6. Implement `internal/netpolicy` and the restricted HTTP-client factory; complete SSRF, DNS pinning, proxy, TLS/SNI, URL canonicalization, and redirect tests before external-target support.
7. Implement one-attempt HTTP Adapter and HTTP Oracle using the shared network policy.
8. Implement Runner lifecycle, cancellation, worker ownership, initial/final observations, and evidence finalization.
9. Implement evaluator and exact JSON comparison semantics.
10. Implement duplicate and out-of-order scenarios.
11. Implement controlled ambiguous-ack demo and scenario.
12. Implement concurrent scenario and measured overlap evidence.
13. Implement JSON/Markdown encoders and safe output publication with separate artifact status.
14. Implement CLI commands and exit-code contract.
15. Implement vulnerable/safe demo and full end-to-end tests.
16. Decide whether CLI Oracle meets its security bar for v1.0.0; otherwise defer it.
17. Complete bilingual documentation, runtime CI matrix, release builds, and release notes.

SQL Oracle and broker-specific adapters remain outside the MVP.

## 26. Definition of architectural readiness

Architecture is ready for implementation only when:

- specification and architecture have no unresolved contradictions;
- package responsibilities and dependency direction are fixed;
- Runner/Scenario/Adapter/Oracle contracts and typed error categories are agreed;
- Runner ownership of IDs, cancellation, worker joining, and delivery lifecycle is explicit;
- EvidenceEvent envelope, including `DeliverySkipped`, delivery/scenario state transitions, sequence rules, finalization count semantics, Oracle-state/evidence separation, and incomplete-run semantics, is defined;
- Oracle trust and consistency limitations are explicit;
- initial/final observation behavior is testable;
- scenario semantics, especially ambiguous ACK and concurrency, include a monotonic half-open interval overlap algorithm, explicit attempt-count/duration thresholds, and defined insufficient-evidence behavior;
- experiment result and artifact status are separate;
- HTTP transport configuration, DNS resolution/pinning, actual-peer verification, proxy behavior, TLS/SNI, redirects, and URL canonicalization are specified and security-reviewed;
- JSON decoding, duplicate-key handling, missing/null semantics, and exact numeric comparison are fixed;
- output publication has a documented no-overwrite, atomic-per-file, path-confinement, and partial-pair policy;
- Go version and platform support matrix are declared and represented in CI.

A document being architecturally ready does not mean the implementation is secure or complete. Those claims require passing tests, code review, and release verification.

## 27. Intellectual property and publication boundary

ERK is a generic, independently implemented open-source project.

It must not include LOG-AI proprietary source code, internal courier/transport implementations, production network topology, tunnel or routing configurations, server/cloud access details, customer data, credentials, operational logs, or confidential design decisions.

Examples use synthetic data and independently written implementations. General engineering problems may be discussed, but private implementation details must not be reconstructed in public documentation or code.

All code published under the LOG-AI organization must have documented rights and authorization for open-source release.

## 28. Scope governance

Any proposed scope expansion must document:
- the user problem;
- why it belongs in ERK;
- implementation and security impact;
- maintenance cost;
- compatibility and documentation impact;
- why it cannot remain out of scope.

ERK must remain a focused tool for testing event-processing correctness under controlled delivery uncertainty. It must not claim to be a universal reliability standard, formal verification system, or proof of correctness for distributed applications.

---

**End of Architecture Document**
