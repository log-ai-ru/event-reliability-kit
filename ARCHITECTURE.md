# Event Reliability Kit — Architecture

**Project:** Event Reliability Kit (ERK)  
**Organization:** LOG-AI (`log-ai-ru`)  
**Repository:** `event-reliability-kit`  
**Document version:** 0.4.8  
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
             baseline  |         | scenario input
             observe   |         v
                       |    +-----------+
                       |    | Scenario  |
                       |    | Planner   |
                       |    +-----------+
                       |         |
                       |         | declarative ScenarioPlan
                       |         v
                       |    +-----------+
                       |    | Runner    |
                       |    | execution |
                       |    +-----------+
                       |         |
                       |         | DeliveryCommand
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

The diagram is conceptual. Initial and final Oracle observations are separate calls in the execution lifecycle. The Scenario Planner does not execute delivery operations.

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
│   ├── scenarios/          # declarative scenario plans
│   ├── runner/             # run lifecycle and orchestration
│   ├── adapter/
│   │   └── http/           # one-attempt HTTP delivery
│   ├── oracle/              # state observation implementations
│   ├── netpolicy/           # shared URL, DNS, IP and dial policy
│   ├── evaluator/           # pure invariant evaluation
│   ├── evidence/            # append-only run evidence collector
│   ├── report/              # JSON and Markdown encoders
│   └── output/              # safe artifact publication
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
- create the unique `RunID` for the execution;
- construct concrete adapters, oracles, runner, evaluator, evidence collector, and reporters;
- pass the already-created `RunID` to the Runner;
- propagate process cancellation;
- map execution and output outcomes to documented exit codes.

The composition root is the only place that should know the concrete implementations needed to assemble a run.

The composition root creates `RunID`. The Runner must not generate or replace it.

The composition root does not execute scenario plans or allocate delivery-attempt identities.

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
- delivery command and delivery attempt;
- typed run, scenario, event, delivery, invariant, and target identifiers;
- scenario identity and result;
- transport outcome;
- observation and Oracle status;
- invariant definition and result;
- execution result.

Domain objects whose identity or contents must remain stable are immutable through their public API. Their internal fields are unexported, construction is controlled by validated constructors, and public methods expose read-only values or defensive copies.

This immutability rule applies to every field of the relevant domain models, not only their payloads. In particular, `LogicalEvent`, `DeliveryAttempt`, and `DeliveryCommand` expose no exported mutable identity, association, or target fields. If `DeliveryResult` is represented as an immutable domain value, it follows the same rule: private fields, validated construction, read-only accessors, and defensive copying of mutable data.

`LogicalEvent` owns its validated payload through an unexported field. Its payload is not directly accessible outside `internal/model`. Construction validates the payload and establishes defensive ownership by copying the input bytes. A public accessor returns a defensive copy and never exposes the internal byte slice.

`DeliveryAttempt` and `DeliveryCommand` also use unexported fields and controlled constructors. Their public API exposes read-only accessors. The event/attempt identity relationship is validated when the command is constructed and again at the Adapter execution boundary.

The model defines distinct identifier types:

```go
type RunID string
type SuiteID string
type ScenarioID string
type EventID string
type DeliveryID string
type InvariantID string
type TargetID string
type OracleID string
```

The named types above are identifier representations, not permission to expose mutable domain structs with exported identity fields.

`internal/model` does not define evidence-record types, evidence envelopes, evidence sequences, or evidence snapshots. It also does not own report-format metadata. Those types belong to the packages that own their respective contracts: `internal/evidence` and `internal/report`.

Domain types must not import HTTP implementation packages or perform I/O.

### 7.4 `internal/generator`

Responsibilities:

- generate synthetic logical events;
- provide stable event identity within a run;
- generate scenario metadata and payloads;
- support explicit deterministic seeds;
- enforce generation limits;
- construct logical events through the validated `model.LogicalEvent` constructor;
- produce payloads that satisfy the event JSON validation contract defined in §9.

Generated payloads must not bypass the validation and ownership rules of `LogicalEvent`.

The generator does not know target URLs, HTTP, retries, Oracle behavior, or business correctness.

A deterministic seed makes generated inputs reproducible for a fixed generator version. It does not promise identical timestamps, scheduling, or external-system behavior.

### 7.5 `internal/scenarios`

Each Scenario Planner creates a declarative `ScenarioPlan` for one configured scenario:

- `duplicate`;
- `out-of-order`;
- `ambiguous-ack`;
- `concurrent`.

The Scenario Planner defines what the experiment intends to execute. Its output is a declarative plan containing ordered delivery steps and, where required, bounded concurrent groups and barrier requirements.

The Scenario Planner does not execute deliveries, call the Adapter, create goroutines, invoke the Oracle, append evidence, or write reports. It does not receive a delivery-execution capability.

The Runner is the only component that interprets and executes a `ScenarioPlan`. There are no alternative execution paths from Scenario code to the Adapter.

Scenario-specific parameters and the resulting plan must be validated before execution. Scenario planning must not mutate the validated suite.

### 7.6 `internal/runner`

The Runner owns the run lifecycle:

- receive the `RunID` created by the composition root;
- create the run context and deadline;
- allocate delivery IDs and attempt numbers when materializing plan steps;
- create and own the run-scoped evidence collector;
- obtain the initial observation;
- request declarative plans from Scenario Planners;
- record the effective parameters and complete plans;
- execute scenario operations;
- enforce global limits and cancellation;
- obtain the final observation when the lifecycle permits;
- invoke invariant evaluation;
- derive the experiment result;
- return a completed execution result to the reporting stage.

The Runner does not create or replace `RunID`. It does not interpret HTTP status codes as business correctness and does not serialize JSON or Markdown.

The Runner executes only the steps declared by a validated `ScenarioPlan`. It must not add hidden retries or invent additional delivery steps.

The Runner creates `DeliveryID` values and attempt numbers when it materializes plan steps. It does not assign evidence event sequence numbers; the Evidence Collector owns sequence assignment.

### 7.7 `internal/adapter/http`

Responsibilities:

- construct and send one authorized delivery attempt;
- use the supplied logical event and delivery identity;
- enforce destination policy at connection time;
- enforce timeouts and request/response limits;
- capture the actual HTTP-operation start and completion using `time.Now()`, retaining the process-local monotonic clock readings in the returned `time.Time` values;
- return the captured start and completion values to the Runner as process-local measurements;
- classify the transport outcome conservatively;
- return bounded, sanitized response metadata;
- close response bodies and release resources;
- honor cancellation.

The HTTP operation interval begins immediately before the HTTP operation is initiated. It includes DNS resolution, connection establishment, TLS negotiation, request transmission, waiting for the response, reading the bounded response body, and closing the response body.

`CompletedAt` is captured only after the bounded response-body handling has completed and the body has been closed. If the operation ends with a network error, context cancellation, or deadline, `CompletedAt` is captured when that operation terminates.

The Adapter does not retry, change event identity, inspect business state, decide the overall result, calculate run-relative elapsed values, or write directly to the evidence collector.

The Adapter's returned `time.Time` measurements are process-local values. They are consumed by the Runner in the same process and must not be serialized into evidence or reports.

### 7.8 `internal/oracle`

The Oracle obtains application-state observations. It does not deliver events and does not evaluate invariants.

Initial MVP implementation: HTTP Oracle.

CLI Oracle is included in v1.0.0 as an optional, explicitly enabled capability and is disabled by default. It must not be enabled merely because a suite requests it. Its executable allowlist and execution policy are operator-controlled and outside the suite.

The CLI Oracle must use `exec.CommandContext` with executable and arguments passed separately. It must not invoke a shell or construct a shell command string. The configured executable must resolve to an approved absolute path. The implementation must use a controlled environment and working directory and enforce bounded execution duration, stdout, stderr, and invocation count. Child processes must be terminated and reaped on cancellation.

An executable allowlist is not an operating-system sandbox. The process boundary and resource caps are mandatory; the allowlist alone is not sufficient isolation.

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
- the complete declarative scenario plan and logical event catalogue;
- scenario-planned logical order and actual delivery order;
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
- return complete encoded artifact byte sequences to `internal/output`.

`internal/report` does not create, open, or write files. It does not choose filesystem paths or publish artifacts.

JSON and Markdown must derive from the same evidence model. Formatting must not change the experiment result.

Report rendering must escape untrusted values appropriately. Markdown output must not permit target-controlled content to inject misleading headings, links, or raw HTML.

## 8. Dependency direction and component contracts

### 8.1 Dependency rules

- `model` imports no other ERK package.
- `generator` may depend on `model`.
- `scenarios` depends on `model` and produces declarative plans. It does not import concrete adapters, oracles, evidence storage, or reporters.
- `adapter/http` depends on `model` and `netpolicy`.
- `oracle` depends on `model` and `netpolicy` (and on the process policy for the optional CLI implementation).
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

**Scenario planning contract**

A Scenario Planner receives validated scenario input and returns a declarative `ScenarioPlan`.

The plan contains:

- ordered plan steps;
- delivery-step references to logical events;
- a complete logical event catalogue;
- logical target references;
- scenario-step identifiers;
- bounded concurrent groups where applicable;
- barrier requirements where applicable;
- explicit scenario execution parameters;
- configured overlap thresholds where applicable.

The logical event catalogue is part of the normalized plan itself, not merely a set of unresolved `event_id` references. It preserves the logical ordering and each event's `event_id` and sequence/version metadata. The ordered plan steps separately preserve actual delivery ordering and identify the logical events used by each step. Concurrent group membership, barriers, and target references are retained so the report can reconstruct logical order versus intended delivery order without the original suite file.

The plan does not contain runtime IDs, timestamps, evidence sequence numbers, or concrete destination URLs. It does not need to retain raw event payloads indiscriminately; payloads are subject to data minimization and may be represented by safe summaries or digests where the full payload is not required.

The Scenario Planner does not execute the plan. It does not call the Adapter, create goroutines, invoke the Oracle, or append delivery evidence.

**Runner plan execution contract**

The Runner interprets the declarative plan and materializes each concrete delivery attempt.

For every delivery step that the Runner materializes, it:

1. allocates a unique `DeliveryID`;
2. allocates the attempt number;
3. constructs a `DeliveryAttempt`;
4. constructs a `DeliveryCommand` containing the logical event, attempt, and typed `TargetID`;
5. validates the event/attempt identity relationship;
6. registers the materialized attempt through the appropriate delivery lifecycle event;
7. submits a started command exactly once to the Adapter, or records a deliberate skip.

The Runner validates that `DeliveryCommand.Event().ID()` equals `DeliveryCommand.Attempt().EventID()` before dispatch. A mismatch is a typed validation error and must prevent transmission.

A retry is a new plan step or an explicitly declared repeated attempt referring to the same `event_id`; it always receives a new `delivery_id` and the appropriate attempt number.

Scenario code does not create runtime delivery identities, timestamps, evidence sequence numbers, goroutines, or delivery operations itself.

A plan contains no runtime IDs or timestamps. The Runner allocates runtime identities when materializing attempts, records dispatch timestamps, and owns evidence sequence assignment through the evidence collector.

**Runner-to-adapter contract**

The Runner submits exactly one `DeliveryCommand` per Adapter call. The Adapter executes exactly one attempt and does not retry, mutate event identity, or write directly to the evidence collector.

The Adapter validates the command identity invariant at the execution boundary:

`command.Event().ID() == command.Attempt().EventID()`

If the invariant is violated, the Adapter returns a typed validation error before transmitting any request.

The Adapter returns a typed `DeliveryResult` containing:

- transport classification;
- actual client-operation start as `StartedAt time.Time`, when available;
- actual client-operation completion as `CompletedAt time.Time`, when available;
- bounded response metadata;
- HTTP status when an HTTP response was received;
- a typed error where applicable.

`StartedAt` is captured immediately before the HTTP operation is initiated.

`CompletedAt` is captured after the bounded response-body handling has completed and the body has been closed, or when the operation terminates with a network error, cancellation, or deadline.

The measured interval includes DNS resolution, connection establishment, TLS negotiation, request transmission, waiting for the response, bounded response-body reading, and response-body closure.

The returned `time.Time` values retain their Go monotonic clock readings while they remain in-process. The Adapter does not need to know the Runner's `runOrigin` and does not calculate run-relative elapsed values.

**Delivery lifecycle ownership**

The Runner owns the attempt lifecycle. Immediately before invoking the Adapter, it appends `DeliveryStarted`; after the Adapter returns, it appends exactly one terminal delivery record.

The terminal event is selected according to the execution lifecycle, not according to whether the business outcome is known:

- `DeliveryCompleted` means the Adapter call returned and the one-attempt operation reached its terminal return condition. This includes successful HTTP responses, HTTP error responses, connection errors, DNS errors, and transport failures.
- `DeliveryInterrupted` means the operation was actively terminated by cancellation or deadline while the Adapter call was in progress.

`OUTCOME_UNKNOWN` does not by itself cause `DeliveryInterrupted`. An attempt may have an unknown transport outcome and still end with `DeliveryCompleted` because the Adapter returned with a classified transport result.

Examples:

| Situation | Terminal evidence event |
|---|---|
| HTTP 200 response received | `DeliveryCompleted` |
| HTTP 500 response received | `DeliveryCompleted` |
| Connection rejected before request transmission | `DeliveryCompleted` |
| Transport error with an unknown delivery outcome | `DeliveryCompleted` |
| Adapter operation terminated by context cancellation | `DeliveryInterrupted` |
| Adapter operation terminated by run deadline | `DeliveryInterrupted` |

A skipped materialized attempt is recorded as `DeliverySkipped` with the `scenario_step`, `event_id`, allocated `delivery_id`, `attempt_number`, and typed `skip_reason`. It does not receive `DeliveryStarted`.

A delivery is counted as materialized for evidence accounting only when it is registered by `DeliveryStarted` or `DeliverySkipped`. Merely constructing an in-memory command does not register a materialized attempt.

If cancellation or a prior fatal error prevents a planned step from being registered through either `DeliveryStarted` or `DeliverySkipped`, that step contributes to `unmaterialized_attempts`; it does not receive a fabricated delivery ID or delivery event.

**Timing ownership**

The Runner creates and retains `runOrigin` using `time.Now()` at the beginning of the run. The Adapter independently captures `StartedAt` and `CompletedAt` using `time.Now()` around the actual HTTP operation.

After the Adapter returns, the Runner computes:

- `adapter_elapsed_start_ns = StartedAt.Sub(runOrigin).Nanoseconds()`;
- `adapter_elapsed_end_ns = CompletedAt.Sub(runOrigin).Nanoseconds()`.

These calculations use the process-local monotonic readings retained in the `time.Time` values. The Runner must not call `UTC`, `Round`, or another operation that strips the monotonic component before calculating the relative values.

If a measurement is unavailable, the corresponding relative value is omitted and the evidence must preserve that absence.

The Runner writes only run-relative elapsed values to evidence. The Adapter's process-local `time.Time` values are never serialized into evidence, JSON reports, or Markdown reports.

`duration_ns` MUST equal `adapter_elapsed_end_ns - adapter_elapsed_start_ns` when both values are present and valid.

The event sequence records lifecycle order. Adapter measurements, normalized by the Runner against `runOrigin`, are the timing evidence used for overlap calculations. Runner dispatch timestamps and UTC wall-clock timestamps are not substitutes for actual client-operation intervals.

Concurrent intervals use the half-open interval convention `[start, end)`.

**Runner-to-oracle contract**

The Runner requests one observation with an explicit phase (`initial` or `final`). The Oracle returns either a validated observation or a typed acquisition/validation error. It does not evaluate invariants and does not turn an error into an empty state.

A failed acquisition is still recorded as one `ObservationRecorded` event for the relevant phase, with an explicit acquisition-error status and safe error category. The absence of the required observation record is an evidence-completeness failure.

**Runner-to-evaluator contract**

The Runner invokes the evaluator only with the observations required by the invariant contract. The evaluator is deterministic and performs no I/O. Missing required observations are a run-level evidence error, not an invariant `FAIL`.

**Evidence ownership**

Only the Runner and its run-scoped workers append execution evidence. Adapters and oracles return facts; they do not mutate shared evidence. The evidence collector serializes concurrent appends under one lock, assigns the monotonically increasing sequence number, validates record transitions, and returns immutable snapshots.

**Concurrency ownership**

The Runner owns the root context, cancellation function, start barrier, worker group, and wait group. A scenario may declare bounded concurrent groups in its plan but may not create untracked goroutines. On cancellation or fatal error, the Runner cancels the shared child context, releases or aborts barrier waiters, waits for all owned workers, and only then finalizes the evidence snapshot.

**Error contract**

Errors retain their originating category and wrapped cause. The error taxonomy uses these stable categories: `CONFIG_INVALID`, `POLICY_DENIED`, `TRANSPORT_ERROR`, `ORACLE_UNAVAILABLE`, `OBSERVATION_INVALID`, `SCENARIO_ERROR`, `EVALUATION_ERROR`, `REPORT_ENCODING_ERROR`, `ARTIFACT_OUTPUT_ERROR`, and `CANCELLED`. A component must not translate an error from one category into another merely to simplify its caller. Concrete errors carry a safe diagnostic and the originating operation; they do not include credentials or unredacted response bodies. Go errors preserve causes and support `errors.Is`/`errors.As` matching.

### 8.4 Typed error and result boundaries

Transport errors are facts about an attempt, not automatic run failures. Oracle errors prevent reliable evaluation when the affected observation is required. Evaluator errors mean the invariant could not be evaluated reliably. Report/output errors occur after experiment finalization and remain artifact errors.

The Runner is the only component that derives the experiment-level `PASS`, `FAIL`, or `ERROR` status. The reporter and output writer cannot revise it.

### 8.5 Consumer-facing contract signatures

The following Go-like signatures make the package boundary concrete. They are contract sketches; domain field definitions are governed by the evidence/model sections, and implementation must preserve these method semantics.

```go
type ScenarioPlanner interface {
    BuildPlan(input ScenarioInput) (ScenarioPlan, error)
}

type DeliveryPort interface {
    Deliver(ctx context.Context, command model.DeliveryCommand) (model.DeliveryResult, error)
}

type ObservationPort interface {
    Observe(ctx context.Context, request model.ObservationRequest) (model.Observation, error)
}

type EvidenceCollector interface {
    Append(command evidence.AppendCommand) (sequence uint64, err error)
    Finalize(request evidence.FinalizationRequest) (evidence.Snapshot, error)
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

The `ScenarioPlanner` interface returns a declarative plan only. It has no delivery method or delivery capability.

Contract semantics:

- `BuildPlan` is deterministic for the same validated input and does no I/O.
- `Deliver` performs exactly one attempt using the supplied `DeliveryCommand`. The command's event and attempt identities must match. A mismatch is rejected before transmission. The Adapter returns actual operation timing as process-local `time.Time` values when available; the Runner converts these values to run-relative elapsed nanoseconds. A timeout after transmission may return a result with `OUTCOME_UNKNOWN`; it must not claim the operation was not applied. A returned error is typed and does not erase any partial transport facts in the result.
- `Observe` performs one observation request and returns either a validated observation or a typed error.
- `Append` serializes one evidence append. `Finalize` receives only Runner-owned finalization facts through `FinalizationRequest`. The Collector independently validates lifecycle completeness, calculates `event_count`, summary counts, and `evidence_complete`, constructs `RunFinalized`, assigns its sequence, appends it, seals itself, and returns an immutable snapshot. The caller cannot supply or override Collector-derived fields.
- `Evaluate` performs no I/O and returns one result per declared invariant. It cannot access the Runner or Oracle.
- `Encode` is a pure transformation of one immutable snapshot; every requested format is fully encoded before publication starts.
- `Publish` applies the output-directory and no-overwrite policy and returns per-artifact outcomes. It cannot alter the experiment status.

The signatures intentionally avoid an interface for Scenario execution: the Runner interprets a declarative plan and owns every goroutine, barrier, delivery call, and evidence append.

## 9. Domain identity and event model

A logical event and a delivery attempt are different entities.

The composition root creates `run_id` from 128 bits obtained from `crypto/rand`, encoded as 32 lowercase hexadecimal characters. The ID is not supplied by the suite. This restricted alphabet is also used when deriving artifact basenames. A collision is handled as an existing-output error; ERK never overwrites the colliding artifact.

The composition root creates the `RunID` and passes it to the Runner. The Runner does not generate or replace it.

The model defines distinct identifier types:

```go
type RunID string
type SuiteID string
type ScenarioID string
type EventID string
type DeliveryID string
type InvariantID string
type TargetID string
type OracleID string
```

Identity ownership:

- `run_id` identifies one execution and is allocated by the composition root.
- `event_id` identifies the logical business event and remains stable across retries/repeated deliveries.
- `delivery_id` identifies one transmission attempt and is allocated by the Runner when materializing a plan step.
- `attempt_number` is allocated by the Runner and is descriptive sequence metadata, not a substitute for either ID.
- `scenario_id`, `invariant_id`, and `target_id` are distinct typed identifiers. Their values originate from validated suite definitions.

The Evidence Collector, not the Runner, assigns evidence event sequence numbers.

The Runner validates identity relationships before dispatch. Adapters must not generate a new logical event ID or silently reuse a delivery ID.

### 9.1 Logical event payload and ownership

The logical event is represented by a transport-neutral model type with private fields:

```go
type LogicalEvent struct {
    id      EventID
    payload json.RawMessage
}
```

The fields are unexported. Other packages cannot modify the event ID or payload directly.

Construction must use a validated constructor:

```go
func NewLogicalEvent(id EventID, payload []byte, maxPayloadBytes int) (LogicalEvent, error)
```

The constructor:

1. rejects an invalid or empty event identity;
2. enforces the effective configured payload-size limit;
3. validates that the input contains exactly one syntactically valid JSON value followed only by optional JSON whitespace;
4. rejects duplicate object member names recursively at every nesting level;
5. applies the numeric token, significant-digit, and exponent limits defined in §13.3;
6. preserves the original JSON representation and numeric tokens without decoding numbers through `float32` or `float64`;
7. defensively copies the validated input bytes into storage owned by the resulting `LogicalEvent`.

The effective payload-size limit is supplied by validated execution configuration. The constructor must not introduce an unrelated hardcoded size limit.

Read-only accessors expose the event identity and return a defensive copy of the payload:

```go
func (e LogicalEvent) ID() EventID {
    return e.id
}

func (e LogicalEvent) Payload() json.RawMessage {
    return bytes.Clone(e.payload)
}
```

The accessor must never expose the internal backing array. A caller may modify the returned bytes without changing the event's stored payload.

`LogicalEvent` values may be copied between packages because their payload storage is private. No package outside `internal/model` may mutate the internal payload. Code inside `internal/model` must preserve the same ownership invariant.

Payload validation occurs before the Runner materializes a `DeliveryCommand`. Generator-produced events must use the same validated construction path. The Adapter is not a substitute for event validation.

### 9.2 Delivery attempt and command

A delivery attempt identifies one concrete transmission attempt:

```go
type DeliveryAttempt struct {
    id            DeliveryID
    eventID       EventID
    attemptNumber uint32
}
```

The attempt is constructed only through a validated constructor:

```go
func NewDeliveryAttempt(
    id DeliveryID,
    eventID EventID,
    attemptNumber uint32,
) (DeliveryAttempt, error)
```

Read-only accessors expose its values:

```go
func (a DeliveryAttempt) ID() DeliveryID
func (a DeliveryAttempt) EventID() EventID
func (a DeliveryAttempt) AttemptNumber() uint32
```

A delivery command is the immutable instruction to execute that attempt:

```go
type DeliveryCommand struct {
    event   LogicalEvent
    attempt DeliveryAttempt
    target  TargetID
}
```

The command is constructed through a validated constructor:

```go
func NewDeliveryCommand(
    event LogicalEvent,
    attempt DeliveryAttempt,
    target TargetID,
) (DeliveryCommand, error)
```

The constructor validates:

`event.ID() == attempt.EventID()`

It also rejects an invalid target identity.

Read-only accessors expose the command values:

```go
func (c DeliveryCommand) Event() LogicalEvent
func (c DeliveryCommand) Attempt() DeliveryAttempt
func (c DeliveryCommand) TargetID() TargetID
```

Because `LogicalEvent` itself has private fields and a defensive payload accessor, returning it by value does not expose mutable internal payload storage.

The command contains the logical event, one concrete attempt, and a logical target identity. It does not contain an arbitrary destination URL.

The Runner creates the command and validates the event/attempt identity invariant. The Adapter repeats this validation at its execution boundary. A mismatch is rejected before network transmission.

Destination configuration is resolved and validated separately through the composition root and shared `netpolicy` boundary. A `TargetID` is not a URL and must not bypass destination policy.

### 9.3 Transport outcome semantics

Transport outcomes describe only what the client observed at the transport boundary. They do not establish business success.

The MVP uses exactly these values:

- `NOT_SENT`
- `OUTCOME_UNKNOWN`
- `HTTP_RESPONSE_RECEIVED`

Definitions:

- `NOT_SENT`: the Adapter can establish that no HTTP request data was transmitted to the target.
- `OUTCOME_UNKNOWN`: request data may have been partially or fully transmitted, or the request may have reached the server, but no reliable HTTP response was received.
- `HTTP_RESPONSE_RECEIVED`: the Adapter received an HTTP response, regardless of its status code, including 3xx, 4xx, and 5xx.

`HTTP_RESPONSE_RECEIVED` means only that an HTTP response was received. It does not mean that the business operation succeeded, that a transaction was committed, or that the requested state transition occurred.

HTTP status is recorded separately when a response was received. Neither the transport outcome nor the HTTP status alone proves business correctness. Business correctness is evaluated from the required Oracle observations and declared invariants.

`NOT_SENT` is assigned conservatively:

- DNS resolution failure before any connection or request transmission may be classified as `NOT_SENT` when the Adapter can establish that no HTTP request data was transmitted.
- Connection refusal or connection failure before request transmission may be classified as `NOT_SENT` only when the Adapter can establish that no request data was transmitted.
- If request data may have been partially transmitted, the outcome is `OUTCOME_UNKNOWN`.
- If the request may have reached the server but no reliable HTTP response was received, the outcome is `OUTCOME_UNKNOWN`.
- The mere presence of an `http.Client` error is not sufficient evidence for `NOT_SENT`.

The Adapter must classify based on the operation stage and available transport facts, not by guessing from an error string.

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
SCENARIO_PLANNING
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

### 10.3 Scenario planning and execution

The Runner asks each Scenario Planner to build a declarative plan. The Runner records the normalized effective parameters and complete plan before executing that scenario.

The Runner then materializes and executes plan steps. It records planned order and actual start/completion times. Any materialized delivery step deliberately not started is recorded with `DeliverySkipped`; non-delivery scenario work is represented in the terminal `ScenarioCompleted` summary.

A planned delivery step that was not registered through `DeliveryStarted` or `DeliverySkipped` is accounted for as an unmaterialized attempt. It does not receive a fabricated delivery ID or delivery event.

### 10.4 Final observation

The final observation is required for business-state evaluation. If scenario execution fails, the Runner may still attempt the final observation when the run context and safety policy permit; the report must preserve the execution error and observation result independently.

### 10.5 Evaluation

The evaluator runs only when the observations required by the invariant contract are valid. Initial and final snapshots must not be conflated. Invariants that compare a delta or transition must explicitly declare that they require both observations.

### 10.6 Result finalization

The experiment result is finalized before report encoding and file writing. A later report-writing failure must not rewrite a valid experiment `PASS` into an experiment `ERROR`; it produces a separate artifact/output failure.

## 11. Scenario execution semantics

### 11.1 Duplicate

The scenario plan contains repeated delivery steps referring to the same logical event. Each materialized step receives a distinct delivery ID. Repetition count and ordering are explicit. The final state is evaluated against the suite's business invariants.

### 11.2 Out-of-order

The scenario plan defines logical sequence/version and a delivery order that differs from it. Both orders are represented in the declarative plan and recorded in evidence. The tool does not prescribe the SUT's handling strategy; the suite defines the expected final state.

### 11.3 Ambiguous acknowledgement

For the controlled demo, the fault point is server-side and occurs after the demo handler has committed its synthetic operation but before the acknowledgement is delivered. The demo must expose a deterministic way to trigger and record this point.

For arbitrary targets, a client timeout or connection close means only that the client did not obtain a reliable acknowledgement. It does not prove commit or rollback. Any retry is an explicit scenario-plan operation. The report preserves the uncertainty.

The controlled post-commit acknowledgement fault is represented as separate fault-injection evidence. It is not inferred from `DeliveryInterrupted` or from delivery transport metadata.

**Fault-injection evidence contract**

The evidence event type is `FaultInjectionRecorded`. Its envelope context MUST identify the `scenario_id`, `event_id`, and `delivery_id` associated with the controlled fault.

The event is permitted only for a planned `ambiguous-ack` scenario and a delivery that has already entered the `STARTED` state.

Its immutable payload contains:

- `fault_point`: exactly `AFTER_COMMIT_BEFORE_ACK`;
- `triggered`: MUST be `true`;
- `commit_confirmed`: MUST be `true`;
- `acknowledgement_suppressed`: MUST be `true`.

The event records the controlled demo fault only. It MUST NOT be used to establish business state for arbitrary targets or to infer commit from transport outcomes.

At most one `FaultInjectionRecorded` event is permitted for a delivery. Recording this event MUST NOT change the delivery lifecycle, transport outcome, or delivery counters.

The event MUST be included in canonical evidence serialization and covered by the evidence digest.

### 11.4 Concurrent

The scenario plan defines a bounded concurrent group, its delivery steps, barrier requirements, `min_overlap_attempts`, and `min_overlap_duration`.

The Runner owns the barrier and all worker goroutines. The Scenario Planner does not create or start goroutines.

For every attempt that enters the Adapter, the Adapter captures the actual HTTP-operation start and completion using `time.Now()` and returns the resulting process-local `time.Time` values to the Runner. The Runner converts these measurements to run-relative monotonic elapsed nanoseconds using the `runOrigin` established at the beginning of the run.

The measured HTTP-operation interval begins immediately before the HTTP operation is initiated and ends after the bounded response-body handling and body closure are complete, or when the operation terminates with an error, cancellation, or deadline. It includes DNS, connection, TLS, request transmission, response wait, and bounded response-body handling.

The interval is half-open: `[start, end)`. Wall-clock timestamps are for display/correlation only and MUST NOT be used for overlap calculations.

For two intervals A and B, their overlap duration is:

`max(0, min(A.end, B.end) - max(A.start, B.start))`

For a group, ERK evaluates the maximum number of intervals simultaneously active and the duration for which at least the configured number are simultaneously active. End events are processed before start events at an equal timestamp, consistent with half-open intervals. The qualifying duration is the longest contiguous monotonic-time span during which the active count is at least `min_overlap_attempts`.

The suite MUST specify `min_overlap_attempts` (integer >= 2) and `min_overlap_duration` (positive duration). The scenario plan must preserve these effective values. No implicit default threshold is permitted; validation rejects an omitted or non-positive threshold. The configured concurrent group size must be >= `min_overlap_attempts`.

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

Observation timing is defined as follows:

- `Observation.observedAt` represents the wall-clock time at which Oracle observation acquisition completes, whether successfully or with an acquisition error.
- `observationCompletedElapsedNS` represents the monotonic elapsed time from the run origin at that same acquisition-completion point.
- `EvidenceEvent.elapsed_ns` represents the separate time at which the Evidence Collector registers `ObservationRecorded`.
- The Runner derives the monotonic elapsed value from the acquisition-completion timestamp and the run origin. Oracle implementations MUST NOT supply or override run-relative elapsed values.
- The acquisition-completion timestamp and its derived elapsed value MUST be captured before the observation is appended to the Evidence Collector.
- If acquisition completion timing is unavailable, the observation MUST be recorded as an acquisition error with an appropriate safe error category; the Collector MUST NOT substitute its own registration time.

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

The MVP resource limits for a JSON number are: at most 128 bytes in the original token, at most 100 significant decimal digits, and absolute exponent at most 1000. These limits apply to suite values, Oracle observations, and logical event payloads. The implementation may use `math/big` or an equivalent exact decimal parser; it must not silently fall back to floating point.

Event payload validation must preserve original numeric tokens and must not decode them through binary floating-point representations.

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

Suite JSON, Oracle state JSON, and logical event payload JSON must reject duplicate object member names at every nesting level. The standard `encoding/json` struct decoder's last-value-wins behavior is not an acceptable ambiguity policy. Input is scanned with a duplicate-key-aware token validation pass before typed decoding; typed decoding then uses `DisallowUnknownFields` where a fixed schema applies and `UseNumber` for arbitrary JSON values.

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

Each scenario has one terminal status: `PASSED`, `FAILED`, `ERROR`, or `SKIPPED`. Its lifecycle is `PLANNED -> RUNNING -> one terminal status`; terminal states cannot transition again.

The transition from `PLANNED` to `RUNNING` is evidenced by exactly one `ScenarioStarted` event carrying the `scenario_id`. `ScenarioCompleted` is emitted exactly once for every scenario in the validated run plan, including a scenario skipped before execution; a scenario skipped before execution has no `ScenarioStarted` event.

`PASSED` means all declared execution preconditions and scenario-specific execution requirements were established from valid evidence. `FAILED` means valid, sufficient evidence positively demonstrates that a scenario-defined assertion was violated. `ERROR` means the scenario could not be executed or its requirements could not be determined reliably. `SKIPPED` means execution never began because an earlier run-level condition prevented it; it is not a successful outcome.

A delivery transport error is not, by itself, a scenario failure. It may be an expected part of a scenario (for example, an intentionally ambiguous acknowledgement), or it may make a requirement impossible to establish; the scenario definition determines which, and the evidence must preserve the transport fact.

A concurrency group with too few valid intervals or overlap below its configured threshold is `ERROR`, because the intended concurrent condition was not established. A scenario may be `FAILED` only for an explicit scenario assertion whose violation is directly demonstrated; missing, skipped, malformed, or ambiguous evidence yields `ERROR` or `SKIPPED`, never `FAILED`.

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
    event_type
    recorded_at_utc
    elapsed_ns
    scenario_id?
    event_id?
    delivery_id?
    payload
```

The Envelope owns all common identity and event-registration fields:

- `schema_version`;
- `sequence`;
- `run_id`;
- `event_type`;
- `recorded_at_utc`;
- `elapsed_ns`;
- optional `scenario_id`;
- optional `event_id`;
- optional `delivery_id`.

The kind-specific payload contains only facts specific to that event. It must not repeat identifiers already represented in the Envelope.

`recorded_at_utc` and `elapsed_ns` are assigned by the Evidence Collector when the event is appended. Producers must not supply conflicting registration timestamps or elapsed values.

Additional timing fields in a payload are permitted only when they represent a different, explicitly defined measurement. For example, `adapter_elapsed_start_ns` and `adapter_elapsed_end_ns` describe the measured HTTP operation interval; they are not alternative event-registration timestamps.

Rules:

- `schema_version` versions the evidence event format independently of suite, binary, and report versions.
- `sequence` is a strictly increasing unsigned integer assigned by the collector while holding its append lock. It defines canonical record order.
- `recorded_at_utc` is the UTC wall-clock time at which the collector registers the event.
- `elapsed_ns` is monotonic elapsed time from the run origin at the moment the collector registers the event. It is used for within-run event analysis, not as a cross-machine clock.
- optional identity fields are present only when applicable.
- `payload` is a kind-specific typed structure. Arbitrary unvalidated `map[string]any` payloads are prohibited.

Timestamp order is not used as a substitute for `sequence`. Concurrent workers may obtain operation measurements close together or append in a different order; the record sequence is the canonical evidence-log order, while adapter timing fields establish measured delivery intervals.

### 15.2 Required event kinds

The MVP evidence stream includes at least:

| Event type | Envelope identity fields | Kind-specific payload |
|---|---|---|
| `RunStarted` | `run_id` | `suite_id`, `binary_version`, `suite_version`, `suite_digest`, `seed`, complete normalized `effective_config` including `effective_limits` and effective network security policy |
| `ScenarioPlanned` | `scenario_id` | `effective_parameters`, complete declarative `plan`, including complete logical event catalogue |
| `ScenarioStarted` | `scenario_id` | Optional scenario-specific execution metadata |
| `ObservationRecorded` | `scenario_id` when applicable | `phase`, `oracle_id`, `status`, `safe_state` when successfully acquired, optional `state_digest`, `error_category` when unavailable |
| `DeliverySkipped` | `scenario_id`, `event_id`, `delivery_id` | `attempt_number`, `scenario_step`, `skip_reason` |
| `DeliveryStarted` | `scenario_id`, `event_id`, `delivery_id` | `attempt_number`, `scenario_step`, `runner_dispatched_elapsed_ns` |
| `DeliveryCompleted` | `scenario_id`, `event_id`, `delivery_id` | `transport_outcome`, `adapter_elapsed_start_ns`, `adapter_elapsed_end_ns`, `duration_ns`, `http_status` when an HTTP response was received, allowlisted response metadata, `error_category` |
| `DeliveryInterrupted` | `scenario_id`, `event_id`, `delivery_id` | `attempt_number`, `interruption_reason`, `transport_outcome`, available Adapter timing measurements |
| `ScenarioCompleted` | `scenario_id` | terminal `status`, attempt counters, overlap measurements when applicable, `unmet_requirements`, safe error category when applicable |
| `InvariantEvaluated` | `scenario_id` when applicable | `invariant_id`, `path`, `operator`, `result`, safe `diagnostic`; expected/actual values only when permitted by redaction policy |
| `RunFinalized` | `run_id` | `experiment_status`, `evidence_complete`, `event_count`, summary counts |

**Run identity and effective configuration**

`RunStarted` records the suite identity independently of its content fingerprint:

- `suite_id` identifies the configured suite;
- `suite_version` identifies its declared version;
- `suite_digest` fingerprints the suite content and does not replace `suite_id`.

`effective_config` is a complete, normalized, deterministic representation of execution-affecting configuration after defaults and operator permissions have been applied. It includes the complete effective limits and explicit network security mode/policy, including whether the run uses `local-only` or `external-public`.

The effective limits MUST include:

- total run timeout;
- connection and request timeouts;
- observation acquisition timeout;
- maximum request payload size;
- maximum HTTP response body size;
- maximum Oracle observation size;
- maximum event count per run;
- maximum concurrent requests;
- maximum redirect count;
- maximum raw Oracle output size;
- maximum report size.

Execution bounds MUST additionally include:

- maximum scenario count per run;
- maximum delivery attempts.

All limits and execution bounds MUST have explicit effective values in the persisted configuration. Defaults MUST be resolved before `RunStarted` is recorded.

The persisted representation must be sufficient for JSON and Markdown reports to reconstruct the effective run configuration without reopening the original suite file. It must not contain credentials, secret values, or secret-bearing references. Object ordering and normalization follow the deterministic serialization rules in §15.8–§15.9.

**Scenario plan evidence**

`ScenarioPlanned` is required exactly once for every scenario in the validated run plan, before that scenario starts or is skipped.

Its payload contains two distinct fields:

1. `effective_parameters`: the complete validated and normalized effective parameter object for the scenario, including applicable defaults and explicit values.
2. `plan`: the complete declarative `ScenarioPlan` actually returned by the Scenario Planner and accepted by the Runner.

The `plan` field must preserve:

- ordered plan steps;
- a complete logical event catalogue;
- each logical event's `event_id` and sequence/version metadata;
- logical ordering independently of delivery ordering;
- delivery-step references to logical events;
- the actual ordered delivery steps;
- logical target references;
- scenario-step identifiers;
- concurrent group membership;
- barrier requirements;
- configured overlap thresholds;
- other execution-affecting declarative parameters.

The complete logical event catalogue must be embedded in the normalized plan recorded by `ScenarioPlanned`. It is not sufficient to store only event ID references and depend on the original suite file to recover the event metadata. The catalogue and ordered steps together allow a report to reconstruct intended logical order and actual planned delivery order.

The plan must not contain runtime `delivery_id` values, runtime attempt IDs, timestamps, evidence sequence numbers, or resolved destination URLs.

The evidence representation must be sufficient to reconstruct the intended declarative experiment plan without relying on the original suite file. It does not claim that the plan alone reproduces external system behavior or scheduler timing.

The stored plan is the exact normalized declarative plan accepted by the Runner for execution. The Runner must not silently modify the plan after recording it. Runtime materialization adds delivery identities and execution measurements to delivery events; it does not rewrite `ScenarioPlanned`.

Both `effective_parameters` and `plan` must be complete, self-contained, and free of credentials, secret values, and secret-bearing references. Raw payloads are not retained indiscriminately; where payload content is unnecessary, safe summaries or digests are used according to the data-minimization policy. The suite digest remains useful for identifying the source suite but is not a substitute for these fields.

**Observation state and evidence separation**

The Oracle returns a validated full observation to the Runner/Evaluator in memory. The Evaluator receives that actual parsed state; it MUST NOT evaluate a digest or a report-redacted projection.

Evidence/report storage is a separate, policy-controlled projection. For every successfully acquired `initial` and `final` observation, `safe_state` is REQUIRED in the report so Specification §10 and §12 remain satisfied.

If policy prohibits disclosure of every state field, `safe_state` MUST contain the canonical fully-redacted representation:

```json
{ "redacted": true, "reason": "POLICY_RESTRICTED" }
```

This records that the observation was obtained without disclosing its contents. It MUST NOT be replaced with `{}`, `null`, or a fabricated empty baseline.

If a required observation cannot be obtained, the run is `ERROR`; a redaction marker is not a substitute for a missing observation.

`state_digest` is an optional cryptographic digest of a canonical serialization of the complete raw observation, computed before redaction. A digest supports integrity/correlation only and is never an evaluator input or a substitute for state values.

If a required invariant depends on a value that is redacted from the report, the evaluator still uses the in-memory value and the report records the invariant result plus a redacted diagnostic; it MUST NOT reveal the raw value merely to make the report self-contained. Raw observations are not retained in the evidence snapshot by default.

**Observation completeness**

The run requires exactly one `ObservationRecorded` event for phase `initial` and exactly one for phase `final`.

Each required phase record must explicitly state whether acquisition succeeded or failed. A failed acquisition is represented by an `ObservationRecorded` record with an acquisition-error status and safe `error_category`; it is not represented by the absence of an event.

A successfully acquired observation and a failed acquisition are both recorded facts. The former may contain `safe_state` and an optional `state_digest`; the latter must not contain a fabricated state or redaction marker that implies successful acquisition.

If either required phase record is absent, evidence is structurally incomplete and the Collector must reject finalization.

**Delivery timing serialization**

`StartedAt` and `CompletedAt` are process-local `time.Time` values returned by the Adapter to the Runner. They are used only in-process to calculate run-relative elapsed nanoseconds against `runOrigin`.

They MUST NOT be serialized into evidence records, JSON reports, or Markdown reports.

Evidence contains only the calculated relative nanosecond values. `adapter_elapsed_start_ns` and `adapter_elapsed_end_ns` are omitted when the corresponding measurement is unavailable. When both are present, `duration_ns` MUST equal their difference.

**Transport outcome interpretation**

`transport_outcome` uses exactly the values and definitions in §9.3.

`HTTP_RESPONSE_RECEIVED` means an HTTP response was received, including 3xx, 4xx, and 5xx responses. It MUST NOT be interpreted as business success or proof of transaction commit.

`http_status` is present only when an HTTP response was received.

Business state is established through Oracle observations and invariant evaluation. It is not a field inferred from delivery evidence.

`DeliveryInterrupted` records the delivery lifecycle interruption and available Adapter transport/timing facts. It MUST NOT contain `business_outcome_known`. A controlled post-commit acknowledgement fault is represented separately as fault-injection evidence; it is not a business-state assertion embedded in a delivery event.

**Scenario attempt counters**

`ScenarioCompleted` contains these counters:

- `planned_attempts`;
- `materialized_attempts`;
- `started_attempts`;
- `completed_attempts`;
- `interrupted_attempts`;
- `skipped_attempts`;
- `unmaterialized_attempts`.

The counters must satisfy:

```text
planned_attempts =
    materialized_attempts + unmaterialized_attempts

materialized_attempts =
    started_attempts + skipped_attempts

started_attempts =
    completed_attempts + interrupted_attempts
```

A delivery step is counted as materialized when the Runner registers it through `DeliveryStarted` or `DeliverySkipped`, with an allocated `delivery_id` and attempt number.

A materialized attempt deliberately not started is registered through `DeliverySkipped`. A started attempt must terminate as either `DeliveryCompleted` or `DeliveryInterrupted`.

An in-memory command that was constructed but never registered through `DeliveryStarted` or `DeliverySkipped` is not a materialized attempt for evidence accounting. It remains an unmaterialized planned step.

An unmaterialized step has no delivery ID and receives no `DeliverySkipped` or `DeliveryStarted` event. It is counted only in the scenario summary.

The Runner and Collector must validate these equations before accepting `ScenarioCompleted`.

**Finalization count**

`RunFinalized.event_count` is the total number of evidence events in the finalized snapshot, INCLUDING the `RunFinalized` event itself.

Since sequence numbers start at 1 without gaps, `event_count` equals the `sequence` assigned to `RunFinalized` and equals the final snapshot length.

Per-kind summary counts also include `RunFinalized` in the total, with its own kind count equal to 1.

Additional event types may be introduced only through a versioned evidence-schema change. A `RunFinalized` record is appended once and is the final execution event. Artifact publication happens after it and is represented separately as CLI/artifact status; it does not mutate the finalized experiment evidence.

### 15.3 Collector state, lifecycle, and finalization

The collector is run-scoped and owned by the Runner. It provides one serialized append operation:

1. validate the event type and required identity fields;
2. validate lifecycle transitions;
3. assign the next sequence number;
4. assign the Envelope registration time and run-relative elapsed value;
5. append the immutable record;
6. return the assigned sequence.

The append lock protects sequence assignment, timestamp registration, transition validation, and insertion as one critical section. Records are immutable after append. Readers receive a copied immutable snapshot only after the Runner has stopped and joined all workers.

**Delivery lifecycle**

The Collector uses an implicit initial delivery state `UNSEEN`. There is no `DeliveryPlanned` event and no internal `PLANNED` delivery state.

The Collector knows nothing about a delivery until it receives `DeliveryStarted` or `DeliverySkipped`.

The first delivery lifecycle event for a materialized `delivery_id` establishes the state:

- `UNSEEN -> STARTED` on `DeliveryStarted`;
- `UNSEEN -> SKIPPED` on `DeliverySkipped`.

Subsequent permitted transitions are:

- `STARTED -> COMPLETED`;
- `STARTED -> INTERRUPTED`.

`SKIPPED`, `COMPLETED`, and `INTERRUPTED` are terminal states.

The Collector rejects:

- `DeliveryCompleted` without a preceding `DeliveryStarted`;
- `DeliveryInterrupted` without a preceding `DeliveryStarted`;
- `DeliveryStarted` after `DeliverySkipped`;
- any event after a delivery has reached a terminal state;
- duplicate `delivery_id` registration;
- mismatched scenario/event/delivery identities;
- invalid attempt numbers;
- duplicate terminal events.

A `DeliverySkipped` event contains the allocated delivery ID, attempt number, and scenario step. A plan step that was never registered as started or skipped has no delivery ID and is represented only by scenario-level `unmaterialized_attempts`.

**Scenario lifecycle**

The Collector validates scenario planning and transitions:

- every scenario in the validated run plan has exactly one `ScenarioPlanned` event before it starts or is skipped;
- `ScenarioPlanned` contains complete normalized parameters and the complete declarative plan, including the logical event catalogue;
- a scenario that begins execution has exactly one subsequent `ScenarioStarted` and exactly one `ScenarioCompleted`;
- a scenario skipped before execution has no `ScenarioStarted` and exactly one `ScenarioCompleted` with status `SKIPPED`;
- `ScenarioStarted` transitions that scenario from `PLANNED` to `RUNNING`;
- `ScenarioCompleted` transitions it from `RUNNING` to one terminal status (`PASSED`, `FAILED`, or `ERROR`), or from `PLANNED` to `SKIPPED`;
- all scenario events carry the same `scenario_id`;
- no scenario may start or complete twice or transition after completion.

The Collector validates the attempt-counter equations in §15.2 against the delivery lifecycle events and the scenario plan.

**Run lifecycle**

`RunStarted` is unique and must be the first event.

`RunFinalized` is unique and must be the final event.

Before successful finalization, the Collector MUST verify:

1. every scenario in the validated run plan has exactly one `ScenarioPlanned`;
2. every scenario has exactly one `ScenarioCompleted`;
3. every started delivery has exactly one terminal event (`DeliveryCompleted` or `DeliveryInterrupted`);
4. every skipped delivery has no start or terminal completion/interruption event;
5. no delivery remains in `STARTED`;
6. every materialized delivery is represented by a valid delivery lifecycle;
7. all scenario attempt counters satisfy the equations in §15.2;
8. planned and materialized attempts reconcile for every scenario;
9. exactly one `ObservationRecorded` exists for phase `initial`;
10. exactly one `ObservationRecorded` exists for phase `final`;
11. each required observation phase has an explicit success or acquisition-error status;
12. all required lifecycle transitions are valid;
13. all evidence sequence numbers are contiguous and unique;
14. no event has been appended after finalization.

**Evidence completeness and experiment status**

`evidence_complete` describes structural completeness of the required evidence records and validity of their lifecycle transitions. It does not describe whether the experiment succeeded.

In particular:

- `evidence_complete = true` is compatible with `experiment_status = ERROR`;
- a recorded Oracle acquisition failure does not by itself make the evidence structurally incomplete;
- a missing required `ObservationRecorded` event makes evidence structurally incomplete;
- a redacted successful observation remains a recorded observation and does not become an acquisition failure;
- `evidence_complete` MUST NOT be inferred from invariant results or HTTP transport outcomes.

For a successful `Finalize`, the required structural checks must pass and the Collector calculates `evidence_complete = true`. A run with a failed Oracle acquisition can still be finalized with complete evidence and experiment status `ERROR`, provided both required phase records are present and all other structural requirements are satisfied.

#### Согласованность `experiment_status` и `evidence_complete`

`experiment_status` и `evidence_complete` описывают разные аспекты результата запуска:

- `experiment_status` отражает результат эксперимента и вычисляется Runner.
- `evidence_complete` отражает структурную полноту обязательных доказательств и вычисляется Evidence Collector.

Допустимые сочетания:

| `evidence_complete` | `experiment_status` | Допустимость |
|---|---|---|
| `true` | `PASS` | Допустимо |
| `true` | `FAIL` | Допустимо |
| `true` | `ERROR` | Допустимо |
| `false` | `PASS` | Недопустимо |
| `false` | `FAIL` | Недопустимо |

Обязательные правила:

1. Если обязательные доказательства отсутствуют, нарушена последовательность обязательных событий или Collector не может подтвердить структурную полноту запуска, итоговый `experiment_status` должен быть `ERROR`.
2. Неполнота доказательств не является основанием для `FAIL`: `FAIL` означает подтверждённое несоответствие проверяемого бизнес-условия или инварианта при наличии достаточных доказательств.
3. `evidence_complete=false` несовместимо с `PASS` и `FAIL`.
4. `evidence_complete=true` совместимо с `ERROR`, если эксперимент завершился ошибкой, но все обязательные события и результаты ошибок корректно записаны.

**Finalization API and ownership**

The caller must not pass a `RunFinalized` event to the Collector. Doing so would allow the caller to supply fields that belong to the Collector, including `event_count`, `evidence_complete`, and summary counts.

The public finalization input is a separate request containing only facts owned by the Runner:

```go
type FinalizationRequest struct {
    ExperimentStatus ExperimentStatus
}
```

The request MUST NOT contain:

- `event_count`;
- `evidence_complete`;
- Collector-derived summary counts;
- the final evidence sequence;
- Collector registration timestamps.

The contract is:

```go
Finalize(request evidence.FinalizationRequest) (evidence.Snapshot, error)
```

Under the Collector's append lock, `Finalize`:

1. validates the request;
2. validates all scenario and delivery lifecycle requirements;
3. verifies the initial and final observation records;
4. verifies sequence continuity and the absence of unfinished transitions;
5. calculates all per-kind summary counts;
6. calculates `event_count` as the current event count plus one;
7. determines `evidence_complete` according to the structural-completeness rules above;
8. constructs the `RunFinalized` event using the request's `experiment_status` and Collector-derived fields;
9. assigns the next sequence number, which must equal `event_count`;
10. assigns the event-registration timestamps;
11. appends `RunFinalized`;
12. seals the Collector;
13. returns an immutable snapshot whose length equals `event_count`.

The caller cannot provide or override any Collector-derived field.

If any required lifecycle condition is not met, `Finalize` returns a typed error and MUST NOT append `RunFinalized` or seal the Collector.

The Runner must resolve active workers and append their terminal delivery records before calling `Finalize`. It must not use `Finalize` to conceal unfinished work.

A run that cannot complete a required lifecycle transition cannot produce a normal finalized evidence snapshot. If the process is forcibly terminated, in-memory evidence may be lost; the MVP does not promise crash-durable streaming evidence.

### 15.4 Incomplete evidence

A run interrupted before `RunFinalized` is incomplete. ERK must not emit a normal completed report that implies finalization.

If the process is forcibly terminated, in-memory evidence may be lost; the MVP does not promise crash-durable streaming evidence. This limitation must be documented. A future durable journal would be a separate feature with its own atomicity and recovery design.

### 15.5 Report generation

`internal/report` receives one immutable evidence snapshot and renders all requested formats from that same snapshot. It renders the complete requested outputs before publication begins.

Every generated report MUST expose a top-level `report_schema_version` in JSON and a clearly labelled `Report schema version` field in the Markdown report metadata. Both values MUST be identical for the same run and MUST use a quoted semantic-version string. The initial MVP report format version is `1.0.0`.

`report_schema_version` versions the externally consumed JSON/Markdown report structure and its field semantics. It is independent of the evidence event `schema_version`, suite version, ERK binary version, and this architecture document version.

Changing the evidence event format does not automatically change the report schema if the rendered report contract remains compatible; changing the report structure or the meaning/requiredness of report fields requires an appropriate report schema version change.

JSON and Markdown are two representations of the same report contract, not separately versioned schemas.

The JSON report MUST include `report_schema_version` in its top-level report metadata object. The Markdown report MUST include the same value in its leading metadata block, before the substantive report sections.

Consumers MUST NOT infer the report schema version from the evidence schema version, suite version, binary version, filename, or document version.

The report encoder returns complete artifact byte sequences to `internal/output`. It does not write files. `internal/output` owns filesystem publication. This boundary ensures serialization errors and filesystem errors remain distinguishable.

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

### 15.8 Evidence Snapshot Serialization Contract

The Evidence Snapshot has a canonical serialization contract independent of JSON and Markdown report presentation.

The snapshot serialization is used as the stable input to the evidence digest algorithm in §15.9. It is not a report format and must not include report-only metadata or filesystem publication details.

The contract requires:

1. a schema-versioned top-level snapshot representation;
2. an ordered collection of immutable evidence event records;
3. events serialized in ascending `sequence` order;
4. preservation of array order wherever arrays occur in event payloads;
5. deterministic object-key ordering;
6. deterministic JSON string escaping and UTF-8 output;
7. consistent representation of absent optional fields;
8. serialization of only the defined evidence envelope and typed event payload fields;
9. exclusion of process-local values and any data not belonging to the finalized evidence snapshot.

The snapshot serializer must operate on the finalized immutable snapshot. It must not query live execution components, mutate evidence records, or introduce inferred events.

The canonical representation includes the evidence schema version and all finalized events, including `RunFinalized`. It excludes the `evidence_digest` field itself.

The canonical serializer must have dedicated test vectors. Equivalent snapshots with identical evidence content must produce identical canonical bytes regardless of Go map iteration order or in-memory object layout.

The exact hashing procedure and numeric/timestamp serialization constraints are defined in §15.9. This section defines the snapshot serialization boundary and does not duplicate that algorithm.

### 15.9 Evidence digest algorithm

The `evidence_digest` is a SHA-256 digest calculated over the canonical representation of the finalized Evidence Snapshot defined in §15.8, excluding the `evidence_digest` field itself.

The canonical representation is deterministic UTF-8 JSON with the following rules:

1. The top-level object contains the evidence schema version and the ordered event array.
2. Events are serialized in strictly increasing `sequence` order.
3. Object keys are serialized in lexicographic UTF-8 byte order.
4. Arrays preserve their defined order.
5. Strings use deterministic JSON escaping with UTF-8 output.
6. Numeric JSON values are integer-only for timestamps, counters, sequence numbers, and relative nanoseconds. Floating-point values, exponent notation, `NaN`, and infinity are prohibited in the canonical evidence representation. If an exact decimal value is required by an evidence payload, it is represented as a normalized decimal string, never as `float64`.
7. Optional fields that are absent remain absent; they are not converted to `null`.
8. UTC timestamps use normalized RFC3339Nano strings. Relative nanoseconds are serialized as integers. Process-local `time.Time` values and monotonic clock readings are never serialized.
9. The `evidence_digest` field itself is excluded to avoid recursive hashing.
10. No report-only fields, Markdown rendering, output paths, filesystem metadata, or artifact publication results are included.

The canonical serializer is an implementation-owned function with dedicated permanent test vectors. It must produce identical bytes for identical Evidence Snapshot content regardless of Go map iteration order or in-memory object layout.

The digest is calculated after the evidence collector has successfully finalized the snapshot. Its external representation is:

```text
sha256:<64 lowercase hexadecimal characters>
```

The report encoder receives the finalized snapshot and its calculated digest. JSON and Markdown must include the same digest value.

The digest provides integrity identification for the canonical evidence representation. It does not prove that the SUT behaved correctly, that the Oracle is truthful, or that the evidence source itself was not manipulated before hashing.

### 15.10 JSON/Markdown consistency and partial publication

All requested formats are rendered completely from the same immutable evidence snapshot before the first artifact is published.

The report builder calculates one `evidence_digest` according to §15.9 and includes the same `report_schema_version`, run ID, evidence schema version, experiment status, and digest in every format.

Each file is published atomically and independently. A portable atomic transaction across two independent filenames is not assumed.

If JSON publication succeeds and Markdown publication fails (or vice versa), the artifact result is `PARTIAL`; the successfully published file remains available and the CLI identifies exactly which artifact is missing. If neither is published, the result is `FAILED`. If both are published, the result is `WRITTEN`.

Artifact status is reported by the CLI/output result, not retroactively inserted into an already encoded report. This avoids the circular claim that a report can certify the success of its own publication.

## 16. HTTP network boundary

The HTTP Adapter and HTTP Oracle use the same `internal/netpolicy` implementation and the same restricted HTTP-client factory. Separate destination-validation implementations are prohibited because they can drift.

### 16.1 URL parsing and canonicalization

Only absolute `http` and `https` URLs are accepted. Before DNS or network activity, the policy parser rejects:

- missing host, opaque URLs, user information, fragments, control characters, raw backslashes, and malformed ports;
- percent-encoded hostnames and IPv6 zone identifiers;
- non-ASCII hostnames (the operator must provide an ASCII IDNA A-label/punycode hostname);
- ambiguous/non-canonical numeric IPv4 forms such as shortened, integer, octal, or hexadecimal forms;
- malformed IPv6 literals and invalid bracket syntax;
- unsupported schemes and scheme-relative references.

Canonical IPv4 literals are accepted only in the standard four-component decimal form:

```text
127.0.0.1
192.0.2.10
```

Each component must be a decimal octet from 0 through 255. Leading-zero representations are rejected unless the component is exactly `0`.

The following alternative forms are rejected:

- shortened IPv4 forms, such as `127.1`;
- integer IPv4 forms, such as `2130706433`;
- octal representations;
- hexadecimal representations;
- mixed or otherwise non-canonical numeric host forms.

A valid four-component canonical IPv4 literal must be parsed as an IP address before applying any DNS-name ambiguity rule. Therefore `127.0.0.1` is accepted as a valid IPv4 literal and then evaluated by the destination policy.

IPv6 literals are parsed with `net/netip`. IPv4-mapped IPv6 addresses are unmapped before classification. DNS names are normalized to lowercase ASCII, with a single trailing root dot handled consistently. Host and port are validated separately. The HTTP `Host` header is derived from the validated URL; suite-provided overrides are not permitted.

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

The Adapter's operation completion timestamp is captured after this bounded response-body handling and closure, not merely when response headers become available.

### 16.7 Required security tests

Tests must cover proxy environment variables, custom proxy variables, mixed public/private DNS answers, DNS rebinding between separate connections, actual peer mismatch, IPv4/IPv6/mapped IPv6, numeric alternate IP forms, userinfo, backslashes, encoded hosts, zone identifiers, malformed ports, redirects to prohibited ranges, TLS hostname verification, SNI preservation, oversized bodies, and connection reuse being disabled.

The exact Go implementation must be reviewed against the selected Go toolchain's `net/http` behavior before external-target support is declared ready. These controls reduce SSRF risk; they are not a claim of a formally verified network sandbox.

## 17. Process execution boundary

CLI Oracle is included in v1.0.0 as an optional capability, explicitly enabled by the operator and disabled by default. Its executable allowlist and execution policy are operator-controlled and cannot be supplied or widened by a suite.

The implementation must:

- use `exec.CommandContext` with executable and arguments as separate values;
- never invoke a shell or construct a shell command string;
- resolve the configured executable to an approved absolute path before execution;
- use a fixed allowlist and controlled environment/working directory;
- bound execution duration, stdout, stderr, and invocation count;
- terminate and reap the child process on cancellation;
- record exit status and bounded output only after redaction;
- document that an allowlist is not an operating-system sandbox.

The process boundary and resource caps are mandatory. The allowlist alone is not a sandbox and must not be represented as one. CLI Oracle must not be enabled merely because a suite requests it.

If these controls cannot be implemented and tested without weakening the core product, the CLI Oracle implementation must not be released as a weaker substitute. Its inclusion in the v1.0.0 scope does not waive these requirements.

## 18. Resource lifecycle and cancellation

A run has one root context, one deadline, and one Runner-owned worker group. Child operations derive from that context.

The Runner owns:

- the root `context.Context` and cancellation function;
- the concurrent scenario start barrier;
- worker creation and `sync.WaitGroup` lifecycle;
- cancellation propagation;
- worker joining before evidence finalization;
- the run-scoped evidence collector.

Scenarios do not launch untracked goroutines. Adapters and Oracles do not retain work after their call returns. Every goroutine started by ERK has a documented owner and termination path.

On cancellation or a fatal execution error, the Runner cancels the shared child context, releases or aborts blocked barrier participants, waits for all owned workers, records terminal/interrupted outcomes for started attempts, and only then attempts final observation/finalization where the remaining deadline and safety policy permit.

Every operation has bounded:

- request and response bytes;
- event and delivery counts;
- concurrency;
- wall-clock duration;
- Oracle output;
- subprocess output and duration;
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

`run` executes a validated suite with explicit operator permissions, limits, seed, and output configuration.

Its network permission flag is:

- `--allow-external`: switches from the default `local-only` policy (loopback only) to `external-public` (publicly routable destinations only). It does not permit loopback, private/internal, link-local, shared-address/CGNAT, multicast, unspecified, reserved, documentation, benchmarking, or metadata-service destinations. Without this flag, loopback remains allowed and all non-loopback destinations are denied.

The flag applies equally to the target Adapter and HTTP Oracle. It cannot be set by `suite.json`; it is an operator-side CLI permission. A suite cannot weaken or override the effective network policy.

**External-target warning**

Before executing a run against an external target, the CLI MUST display a prominent warning and require explicit operator acknowledgement.

The warning must state that ERK sends real HTTP requests and may:

- create, modify, or delete real business data through the target's behavior;
- trigger downstream jobs, integrations, and workflows;
- send notifications or messages;
- cause external service usage or financial charges;
- produce irreversible side effects that ERK cannot roll back.

The operator must explicitly confirm that they are authorized to test the target and that the target is suitable for the planned experiment.

The warning and acknowledgement requirement cannot be disabled by suite configuration.

ERK is not intended to be run against production systems by default. Production testing requires a separate deliberate authorization and risk assessment by the operator. `--allow-external` grants network permission only; it is not evidence that the operator is authorized to test the target or that the target is safe.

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
- composition-root `RunID` creation and Runner acceptance of the supplied ID without replacement;
- strict suite parsing, duplicate-key rejection, and resource limits;
- deterministic generation;
- declarative ScenarioPlan generation and validation;
- complete logical event catalogue and separate logical/delivery ordering in the normalized plan;
- evidence capture of the exact accepted ScenarioPlan and normalized effective parameters;
- evidence capture of `suite_id`, `suite_digest`, and complete normalized effective configuration, including effective network policy;
- evidence envelope validation and monotonically increasing sequence;
- valid/invalid evidence lifecycle transitions, including implicit `UNSEEN -> SKIPPED`, `UNSEEN -> STARTED`, and rejection of any later transition after a terminal state;
- scenario lifecycle tests for `PLANNED -> RUNNING -> PASSED|FAILED|ERROR`, `PLANNED -> SKIPPED`, and rejection of duplicate/late completion;
- attempt-counter equations and consistency against materialized delivery lifecycle records;
- `RunFinalized` rejection when any scenario or delivery lifecycle remains incomplete;
- `RunFinalized` rejection when either required observation phase record is absent or duplicated;
- failed Oracle acquisition represented by exactly one `ObservationRecorded` event for the relevant phase;
- `evidence_complete` remains true for structurally complete evidence with experiment status `ERROR`;
- `RunFinalized.event_count` includes the finalization event and equals its sequence number and final snapshot length;
- Collector-derived finalization fields cannot be supplied or overridden through `FinalizationRequest`;
- concurrent append race tests;
- invariant path and comparison semantics;
- experiment status precedence;
- report encoding, redaction, and output-status derivation;
- `LogicalEvent` constructor rejects malformed JSON, multiple JSON values, trailing non-whitespace data, duplicate object keys at any nesting level, and payloads exceeding the effective configured size limit;
- event payload numeric validation enforces the token-length, significant-digit, and exponent limits defined in §13.3 without converting through floating point;
- `LogicalEvent` constructor defensively copies input bytes; mutation of the original input after construction does not change the stored payload;
- `LogicalEvent.Payload()` returns a defensive copy; mutation of returned bytes does not change the stored payload;
- `LogicalEvent` exposes no public mutator for its identity;
- `DeliveryAttempt` and `DeliveryCommand` expose no public mutators for identity or target fields;
- immutable `DeliveryResult` values, where used, protect all fields and mutable data through private fields, constructors, accessors, and defensive copying;
- constructors reject invalid delivery identity relationships;
- Adapter repeats the delivery-command identity validation at its execution boundary;
- Adapter returns actual operation start/completion as process-local `time.Time` values;
- Adapter start is captured immediately before the HTTP operation and completion after bounded response-body handling and closure;
- HTTP timing includes DNS, connection, TLS, request transmission, response wait, bounded body read, and closure;
- Runner computes relative timing against its own `runOrigin` and does not require the Adapter to know that origin;
- process-local `time.Time` measurements are not serialized into evidence or reports;
- relative timing calculations preserve monotonic-clock semantics and correctly handle unavailable measurements;
- transport classification tests distinguish proven `NOT_SENT` from conservative `OUTCOME_UNKNOWN`;
- `OUTCOME_UNKNOWN` does not automatically produce `DeliveryInterrupted`;
- terminal delivery event selection distinguishes completed Adapter calls from context/deadline interruption.

### 21.2 Scenario and Runner tests

- duplicate attempts retain `event_id` and receive unique `delivery_id` values;
- out-of-order scenarios preserve planned and actual order;
- Scenario Planner cannot directly execute a delivery;
- Runner executes only steps represented by the recorded declarative plan;
- ambiguous ACK distinguishes controlled post-commit fault injection from unknown external outcome;
- concurrent scenario uses a Runner-owned barrier and records measured client-operation intervals;
- overlap algorithm tests half-open boundary equality, simultaneous start/end ordering, maximum simultaneous count, exact duration threshold, and the case where attempts fail or are cancelled before measurement;
- a concurrency group below its required attempt-count or duration threshold produces scenario `ERROR`, not a false `PASS` or an inferred business `FAIL`;
- cancellation releases barrier waiters and joins every owned worker;
- no evidence append occurs after `RunFinalized`;
- missing initial/final observation produces experiment `ERROR`;
- one started delivery has exactly one terminal record;
- connection refusal before transmission is `NOT_SENT` only when non-transmission is established;
- partial request transmission without a response is `OUTCOME_UNKNOWN`;
- an Adapter-returned unknown transport outcome may terminate with `DeliveryCompleted`;
- context cancellation/deadline while the Adapter operation is active terminates with `DeliveryInterrupted`.

### 21.3 Network-policy and HTTP tests

- `Proxy:nil` ignores environment proxy settings;
- DNS resolution is performed for each new connection;
- mixed allowed/prohibited answer sets fail closed;
- DNS rebinding across connections is revalidated;
- dial uses the validated numeric IP and verifies `RemoteAddr`;
- canonical four-component decimal IPv4 literals are accepted;
- shortened, integer, octal, hexadecimal, and leading-zero alternative IPv4 forms are rejected;
- IPv6, IPv4-mapped IPv6, and unusual numeric URL forms;
- userinfo, backslashes, encoded hosts, zones, malformed ports, and invalid schemes;
- redirects do not follow and cannot reach a prohibited destination;
- HTTPS SNI and certificate hostname validation use the URL hostname;
- TLS verification cannot be disabled through suite input;
- keep-alive reuse and HTTP/2 are disabled in the MVP;
- request/response body and header limits;
- operation completion is captured after bounded response-body handling and closure;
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
- CLI Oracle executable allowlist, timeout, output bounds, controlled environment, working directory, cancellation, child-process termination, and reaping.

### 21.5 Output publication tests

- existing destination is never overwritten by default;
- temporary file is created in the destination directory;
- file is fully written and synced before publication;
- final publication is atomic per artifact and fails closed if the platform/filesystem does not support the required no-overwrite operation;
- path traversal and filename separators are rejected;
- symlinked output directory handling follows the documented policy;
- interrupted writes do not expose a partially written final filename;
- JSON and Markdown are rendered from the same snapshot and share `report_schema_version`, run ID, evidence schema version, status, and `evidence_digest`;
- canonical evidence serialization is stable across map iteration order and equivalent in-memory representations;
- evidence digest test vectors verify SHA-256 output and exclusion of the digest field itself;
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

- suite identity, content/version, and digest;
- ERK version;
- generator version or compatibility identifier;
- seed;
- normalized effective scenario parameters;
- complete declarative scenario plans and logical event catalogues;
- effective limits;
- effective network security policy;
- event and delivery identities;
- observed attempt timings;
- Oracle observations;
- invariant results.

A repeat run may differ because of scheduler timing, target load, external dependencies, and eventual consistency. Documentation must say so clearly.

The recorded plan makes the intended experiment reconstructable. It does not guarantee that the same external target, scheduler, or runtime conditions will produce identical results.

## 23. Go implementation constraints and platform policy

The module uses the Go standard library only and the module path `github.com/log-ai-ru/event-reliability-kit`.

### 23.1 Go version policy

The minimum supported Go version is **Go 1.26**. CI tests the latest available patch release in both supported Go release lines: Go 1.26 and Go 1.27. As checked on 2026-12-23, the official release history lists Go 1.27.5 and Go 1.26.12 as current patch releases. See the official [Go release history](https://go.dev/doc/devel/release).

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
- Keep `LogicalEvent`, `DeliveryAttempt`, and `DeliveryCommand` fields unexported where identity or internal mutable data must be protected.
- Use validated constructors and read-only accessors for those domain models.
- Use defensive copying when constructing logical events and when returning payload bytes to callers.
- Use `bytes.Clone` or an equivalent defensive-copy operation for payload ownership boundaries.
- Validate logical event payload JSON before a `DeliveryCommand` is materialized; enforce single-value JSON, recursive duplicate-key rejection, effective size limits, and the numeric limits defined in §13.3.
- Capture Adapter operation timing with `time.Now()` and retain the returned `time.Time` values only for in-process calculations.
- Define the HTTP-operation completion boundary as completion of bounded response-body handling and closure, or termination due to error/cancellation/deadline.
- Establish one Runner-owned `runOrigin` using `time.Now()` at run start. Compute Adapter-relative elapsed values with `time.Time.Sub` against this origin while both values retain their monotonic readings.
- Do not serialize Adapter `time.Time` measurements. Serialize only run-relative elapsed nanoseconds.
- Do not require the Adapter to receive, retain, or know the Runner's `runOrigin`.
- Do not classify `NOT_SENT` solely from the presence of an HTTP client error.
- Do not treat `OUTCOME_UNKNOWN` as sufficient reason for `DeliveryInterrupted`.

## 24. Fixed architectural decisions

The following decisions are fixed at architecture level:

1. `RunID` is created by the composition root and passed to the Runner. The Runner does not generate or replace it.
2. `delivery_id` and attempt number are allocated by the Runner when materializing a plan step, not by Scenario or Adapter.
3. Scenario Planners produce declarative `ScenarioPlan` values only. They do not execute deliveries or receive a delivery capability.
4. Runner owns plan execution, delivery lifecycle records, cancellation, worker joining, and evidence finalization.
5. Evidence is an append-only, run-scoped event stream with a common versioned envelope, collector-assigned sequence, typed payloads, explicit delivery/scenario transitions, defined finalization count semantics, and validated lifecycle transitions.
6. The Collector uses implicit `UNSEEN` delivery state. There is no `DeliveryPlanned` event or internal `PLANNED` delivery state. The first `DeliveryStarted` or `DeliverySkipped` event establishes the materialized delivery lifecycle.
7. The Collector verifies lifecycle completeness, scenario attempt-counter equations, planned-versus-materialized reconciliation, and the required initial/final observation records before appending `RunFinalized`.
8. `ScenarioPlanned` records normalized effective parameters and the complete declarative plan accepted by the Runner, including the logical event catalogue and the distinction between logical and delivery ordering. Runtime IDs and timestamps are not part of the plan.
9. `DeliveryCommand` contains a `LogicalEvent`, one concrete `DeliveryAttempt`, and a typed `TargetID`. The Runner creates the command and validates the event/attempt identity invariant; the Adapter repeats that validation before transmission.
10. `LogicalEvent`, `DeliveryAttempt`, and `DeliveryCommand` protect all identity, association, target, and mutable data through unexported fields, validated constructors, and read-only accessors. Payload access uses defensive copying. Immutable `DeliveryResult` values follow the same rule.
11. Logical event payloads are validated before delivery-command materialization. They must contain exactly one valid JSON value, reject recursive duplicate object keys, obey the effective configured size limit, and preserve exact numeric tokens within the limits defined in §13.3.
12. The Adapter returns actual operation start/completion as process-local `time.Time` values. The Runner owns `runOrigin` and converts those values to run-relative monotonic elapsed nanoseconds. Only relative values are serialized into evidence and reports.
13. HTTP-operation timing begins immediately before the HTTP operation and ends after bounded response-body handling and closure, or operation termination due to error/cancellation/deadline.
14. `NOT_SENT` requires evidence that no request data was transmitted. When transmission may have begun, the outcome is `OUTCOME_UNKNOWN`.
15. `OUTCOME_UNKNOWN` does not automatically imply `DeliveryInterrupted`. The terminal evidence event depends on whether the Adapter operation returned or was actively interrupted by cancellation/deadline.
16. `HTTP_RESPONSE_RECEIVED` means only that an HTTP response was received, regardless of status. It does not establish business success or transaction commit.
17. `netpolicy` is a shared package used by both HTTP Adapter and HTTP Oracle.
18. The HTTP client disables environment proxies, keep-alive reuse, redirects, and HTTP/2 in the MVP; it uses a custom IP-pinning `DialContext` and standard TLS verification with URL-hostname SNI.
19. Canonical four-component decimal IPv4 literals are accepted; ambiguous alternate IPv4 representations are rejected.
20. Report encoding and filesystem publication are separate. Each artifact is atomically published without overwriting an existing destination; JSON/Markdown pair publication may be partial and is reported as such.
21. Evidence Snapshot serialization has a stable schema-versioned canonical representation. The evidence digest uses SHA-256 over that canonical representation according to §15.9.
22. Minimum Go version is 1.26; CI covers Go 1.26 and 1.27.
23. Initial platform support targets Linux amd64/arm64, macOS arm64/amd64, and Windows amd64, subject to passing runtime CI jobs.
24. External-target execution requires a prominent warning and explicit operator acknowledgement. ERK does not treat `--allow-external` as authorization or as an indication that production testing is safe.
25. CLI Oracle is included in v1.0.0 as an optional capability, disabled by default, with operator-controlled executable allowlisting, process isolation boundaries, execution timeout, output limits, controlled environment, and child-process cleanup. A suite cannot enable it or widen its permissions.

The following detailed contracts must be completed in focused design notes before the corresponding code is written:

- concrete Go struct declarations, JSON tags, and field-level optionality for the contract types in §8.5 and evidence payloads;
- exact IP classification table and custom `DialContext` implementation review;
- exact output-directory trust model and platform-specific atomic-publication tests;
- exact JSON Pointer implementation tests and numeric parser boundary tests;
- canonical evidence serializer implementation and permanent digest test vectors;
- CLI Oracle executable configuration, operator allowlist format, process environment policy, and platform-specific process termination/reaping tests.

These remaining details are implementation specifications within the architecture, not permission to change ownership or weaken the guarantees above. Any change to a fixed decision requires a new Architecture Decision Record and a corresponding update to this document.

## 25. Implementation sequence

1. Confirm that SPECIFICATION.md and ARCHITECTURE.md are approved and mutually consistent.
2. Define domain types, typed identifiers, immutable logical-event payload ownership, immutable delivery-attempt/command/result contracts, suite schema, JSON Pointer semantics, exact numeric semantics, and typed error taxonomy.
3. Implement strict suite validation, duplicate-key rejection, and `erk validate`.
4. Implement declarative Scenario Planners and the complete `ScenarioPlan` model, including its logical event catalogue and distinct logical/delivery ordering.
5. Implement `internal/evidence`: event envelope, typed payloads, sequence assignment, implicit `UNSEEN` delivery lifecycle, scenario transitions, counter validation, planned/materialized reconciliation, required observation-phase validation, `FinalizationRequest`, Collector-owned finalization fields, immutable snapshots, and race tests.
6. Implement composition-root `RunID` creation and Runner-owned delivery identity allocation.
7. Implement deterministic event generation and validated logical-event construction.
8. Before implementing the HTTP Adapter, implement and test the immutable model constructors/accessors and the Runner/Adapter timing contract. Verify that payload and identity mutation cannot cross ownership boundaries and that the Adapter does not depend on the Runner's monotonic clock origin.
9. Implement `internal/netpolicy` and the restricted HTTP-client factory; complete SSRF, DNS pinning, proxy, TLS/SNI, URL canonicalization, and redirect tests before external-target support.
10. Implement one-attempt HTTP Adapter and HTTP Oracle using the shared network policy.
11. Implement the optional CLI Oracle for v1.0.0, disabled by default, with operator-controlled executable allowlisting, controlled process environment, bounded execution/output, cancellation, child termination/reaping, and security tests.
12. Implement Runner lifecycle, declarative plan execution, cancellation, worker ownership, initial/final observations, and evidence finalization.
13. Implement evaluator and exact JSON comparison semantics.
14. Implement duplicate and out-of-order scenarios.
15. Implement controlled ambiguous-ack demo and scenario.
16. Implement concurrent scenario and measured overlap evidence using the defined HTTP-operation interval.
17. Implement canonical Evidence Snapshot serialization, SHA-256 digest, JSON/Markdown encoders, and safe output publication with separate artifact status.
18. Implement CLI commands, external-target warning/acknowledgement, and exit-code contract.
19. Implement vulnerable/safe demo and full end-to-end tests.
20. Complete bilingual documentation, runtime CI matrix, release builds, and release notes.

SQL Oracle and broker-specific adapters remain outside the MVP.

## 26. Definition of architectural readiness

Architecture is ready for implementation only when:

- specification and architecture have no unresolved contradictions;
- package responsibilities and dependency direction are fixed;
- Composition Root/Runner/Scenario Planner/Adapter/Oracle contracts and typed error categories are agreed;
- Composition Root ownership of `RunID` and Runner ownership of delivery IDs are explicit;
- Scenario Planners produce declarative plans only, and the Runner is the sole plan executor;
- domain identity, association, target, and mutable data are protected by unexported fields, validated constructors, read-only accessors, and defensive copying;
- Runner ownership of cancellation, worker joining, and delivery lifecycle is explicit;
- EvidenceEvent envelope, including implicit `UNSEEN` delivery state, scenario transitions, sequence rules, finalization count semantics, Oracle-state/evidence separation, and incomplete-run semantics, is defined;
- every `ScenarioPlanned` event contains normalized effective parameters and the complete declarative plan accepted by the Runner, including the logical event catalogue;
- `RunStarted` records suite identity and complete normalized effective configuration, including the effective network security policy;
- ScenarioCompleted counters distinguish planned, materialized, started, completed, interrupted, skipped, and unmaterialized attempts and satisfy the required equations;
- Collector finalization rejects unfinished scenario or delivery lifecycles, missing/duplicate required observation records, and inconsistent planned/materialized accounting;
- `FinalizationRequest` excludes Collector-owned fields, and the Collector alone calculates `event_count`, summary counts, and `evidence_complete`;
- `evidence_complete` is defined as structural completeness and is independent of experiment success;
- Oracle trust and consistency limitations are explicit;
- initial/final observation behavior is testable, including recorded acquisition failures;
- scenario semantics, especially ambiguous ACK and concurrency, include a monotonic half-open interval overlap algorithm, explicit attempt-count/duration thresholds, and defined insufficient-evidence behavior;
- HTTP timing has one defined start and completion boundary, including bounded response-body handling and closure;
- transport outcomes distinguish proven non-transmission from unknown delivery outcome;
- `OUTCOME_UNKNOWN` is not conflated with an interrupted Adapter operation;
- experiment result and artifact status are separate;
- HTTP transport configuration, DNS resolution/pinning, actual-peer verification, proxy behavior, TLS/SNI, redirects, and URL canonicalization are specified and security-reviewed;
- canonical IPv4 literals are accepted and non-canonical alternate representations are rejected;
- external-target execution requires explicit operator acknowledgement and displays the side-effect warning;
- JSON decoding, duplicate-key handling, missing/null semantics, and exact numeric comparison are fixed;
- output publication has a documented no-overwrite, atomic-per-file, path-confinement, and partial-pair policy;
- Evidence Snapshot serialization and digest algorithm are defined and covered by stable test vectors;
- CLI Oracle is included in v1.0.0 as an optional, disabled-by-default capability with its process security requirements defined;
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