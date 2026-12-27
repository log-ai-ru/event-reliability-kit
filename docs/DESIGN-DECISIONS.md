# Design Decisions

Version: 1.0.0-draft
Status: Accepted
Authority: `ARCHITECTURE.md`, Section 24

## 1. Purpose

This document records the fixed architectural decisions of Event Reliability
Kit (ERK), their rationale, and their consequences.

It does not replace `ARCHITECTURE.md`, `SPECIFICATION.md`, or the
implementation contracts. Those documents remain authoritative for detailed
behavior.

The decisions below are accepted constraints. They MUST NOT be weakened or
reinterpreted by implementation details.

A change to an accepted decision requires a new Architecture Decision Record
(ADR) and corresponding updates to the authoritative architecture and
specification documents.

## 2. Decision status

All decisions in this document have status **Accepted**.

The implementation and tests must preserve the guarantees stated here.
Where an implementation detail is still pending, it does not authorize a
change to the decision itself.

## 3. Run and execution ownership

### DD-001 — Run identity belongs to the composition root

**Decision:** `RunID` is created by the CLI composition root and passed to
the Runner. The Runner MUST NOT generate or replace it.

**Rationale:** Run identity must be established at the application boundary
and remain stable across execution and reporting.

**Consequences:** All run-scoped records and outputs refer to the same
composition-root-assigned identity.

### DD-002 — Runner allocates delivery identity

**Decision:** `delivery_id` and attempt number are allocated by the Runner
when a plan step is materialized.

**Rationale:** Scenario planning describes intent; it does not own runtime
delivery identity.

**Consequences:** Scenario Planners and Adapters cannot independently assign
or replace delivery identity.

### DD-003 — Scenario planning is declarative

**Decision:** Scenario Planners produce declarative `ScenarioPlan` values
only. They do not execute deliveries or receive delivery capabilities.

**Rationale:** Planning and execution must remain separate responsibilities.

**Consequences:** The Runner is the only owner of plan execution.

### DD-004 — Runner owns execution lifecycle

**Decision:** Runner owns plan execution, delivery lifecycle records,
cancellation, worker joining, and evidence finalization.

**Rationale:** A single lifecycle owner prevents competing state transitions
and incomplete finalization.

**Consequences:** Other components provide bounded operations and results;
they do not independently finalize a run.

## 4. Evidence lifecycle and plan semantics

### DD-005 — Evidence is an append-only event stream

**Decision:** Evidence is a run-scoped append-only event stream with a common
versioned envelope, collector-assigned sequence, typed payloads, explicit
delivery and scenario transitions, defined finalization count semantics,
and validated lifecycle transitions.

**Rationale:** Evidence must provide a consistent and auditable account of
what the Runner executed and observed.

**Consequences:** Evidence mutation, arbitrary sequence assignment, and
invalid lifecycle transitions are prohibited.

### DD-006 — Delivery state begins implicitly

**Decision:** The Collector uses implicit `UNSEEN` delivery state. There is
no `DeliveryPlanned` event or internal `PLANNED` delivery state. The first
`DeliveryStarted` or `DeliverySkipped` event establishes the materialized
delivery lifecycle.

**Rationale:** The plan and the materialized execution lifecycle are distinct.

**Consequences:** Collectors and reports must not invent a delivery lifecycle
event that was never recorded.

### DD-007 — Collector verifies completeness

**Decision:** The Collector verifies lifecycle completeness, scenario
attempt-counter equations, planned-versus-materialized reconciliation, and
required initial and final observation records before appending
`RunFinalized`.

**Rationale:** Finalization must prove that the evidence stream is internally
consistent.

**Consequences:** An incomplete or inconsistent stream cannot be finalized
as a complete run.

### DD-008 — Scenario plan evidence records accepted intent

**Decision:** `ScenarioPlanned` records normalized effective parameters and
the complete declarative plan accepted by the Runner. It includes the
logical event catalogue and distinguishes logical ordering from delivery
ordering. Runtime IDs and timestamps are excluded.

**Rationale:** Evidence must preserve reproducible planning intent without
confusing it with runtime-generated values.

**Consequences:** The plan record is stable and independent of runtime
identity allocation and timing.

## 5. Domain model and immutability

### DD-009 — Delivery commands are fully associated

**Decision:** `DeliveryCommand` contains a `LogicalEvent`, one concrete
`DeliveryAttempt`, and a typed `TargetID`. The Runner creates the command
and validates the event/attempt identity invariant. The Adapter repeats
that validation before transmission.

**Rationale:** Both the orchestration and transport boundaries must reject
mismatched delivery data.

**Consequences:** Adapters cannot infer or silently repair event identity.

### DD-010 — Domain values protect their invariants

**Decision:** `LogicalEvent`, `DeliveryAttempt`, and `DeliveryCommand`
protect identity, association, target, and mutable data through unexported
fields, validated constructors, and read-only accessors. Payload access uses
defensive copying. Immutable `DeliveryResult` values follow the same rule.

**Rationale:** Callers must not be able to mutate validated domain values
after construction.

**Consequences:** New code must use constructors and accessors rather than
direct field mutation.

### DD-011 — Event payloads are validated before materialization

**Decision:** Logical event payloads must contain exactly one valid JSON
value, reject recursive duplicate object keys, obey the effective configured
size limit, and preserve exact numeric tokens within the limits defined in
Architecture §13.3.

**Rationale:** Event data is untrusted input and must have unambiguous
semantics before delivery.

**Consequences:** Invalid payloads cannot become delivery commands.

## 6. Timing and transport semantics

### DD-012 — Runner owns run-relative timing

**Decision:** The Adapter returns actual operation start and completion as
process-local `time.Time` values. The Runner owns `runOrigin` and converts
those values to run-relative monotonic elapsed nanoseconds. Only relative
values are serialized into evidence and reports.

**Rationale:** Runtime timing must be measured consistently and must not
depend on wall-clock serialization.

**Consequences:** Adapters do not assign run-relative timestamps.

### DD-013 — HTTP timing includes bounded response handling

**Decision:** HTTP-operation timing begins immediately before the HTTP
operation and ends after bounded response-body handling and closure, or
operation termination due to error, cancellation, or deadline.

**Rationale:** The measurement must cover the complete bounded HTTP
operation rather than only request dispatch.

**Consequences:** Timing semantics remain consistent across successful and
failed operations.

### DD-014 — NOT_SENT requires proof of no transmission

**Decision:** `NOT_SENT` is permitted only when there is evidence that no
request data was transmitted. When transmission may have begun, the outcome
is `OUTCOME_UNKNOWN`.

**Rationale:** A transport error cannot safely imply that the target did
not receive the request.

**Consequences:** Retry and reporting logic must preserve uncertainty.

### DD-015 — Unknown outcome is distinct from interruption

**Decision:** `OUTCOME_UNKNOWN` does not automatically imply
`DeliveryInterrupted`. The terminal evidence event depends on whether the
Adapter operation returned or was actively interrupted by cancellation
or deadline.

**Rationale:** Transport outcome and execution lifecycle are separate facts.

**Consequences:** Evidence must not infer interruption solely from an
unknown delivery outcome.

### DD-016 — HTTP response receipt is not business success

**Decision:** `HTTP_RESPONSE_RECEIVED` means only that an HTTP response was
received, regardless of status. It does not establish business success or
transaction commit.

**Rationale:** Transport-level acknowledgement is not proof of application
state.

**Consequences:** Business correctness is established through Oracle
observations and invariant evaluation.

## 7. Network security

### DD-017 — Network policy is shared

**Decision:** `netpolicy` is a shared package used by both HTTP Adapter and
HTTP Oracle.

**Rationale:** Delivery and observation must enforce the same destination
policy.

**Consequences:** Network policy must not be independently reimplemented
with divergent rules in either component.

### DD-018 — HTTP transport uses restrictive defaults

**Decision:** In the MVP, the HTTP client disables environment proxies,
keep-alive reuse, redirects, and HTTP/2. It uses a custom IP-pinning
`DialContext` and standard TLS verification with URL-hostname SNI.

**Rationale:** Restrictive transport behavior reduces SSRF, proxy-bypass,
connection-reuse, and redirect risks.

**Consequences:** Any relaxation requires an explicit architecture decision
and security review.

### DD-019 — Ambiguous IPv4 representations are rejected

**Decision:** Canonical four-component decimal IPv4 literals are accepted.
Ambiguous alternate IPv4 representations are rejected.

**Rationale:** Address parsing must not permit different components to
interpret the same input differently.

**Consequences:** URL and destination validation must use the canonical
address rules.

## 8. Reporting and evidence integrity

### DD-020 — Serialization and publication are separate

**Decision:** Report encoding and filesystem publication are separate.
Each artifact is atomically published without overwriting an existing
destination. JSON/Markdown pair publication may be partial and is reported
as such.

**Rationale:** Serialization correctness and filesystem behavior are
different failure domains.

**Consequences:** Report encoding errors and artifact publication errors
remain distinguishable.

### DD-021 — Evidence serialization and digest are stable

**Decision:** Evidence Snapshot serialization has a stable schema-versioned
canonical representation. The evidence digest uses SHA-256 over that
canonical representation according to Architecture §15.9.

**Rationale:** A stable digest requires a deterministic and versioned
serialization contract.

**Consequences:** Changes to canonical serialization require explicit
compatibility review and updated permanent test vectors.

## 9. Platform and operator safety

### DD-022 — Minimum Go version

**Decision:** Minimum Go version is 1.27. CI and release automation use
the Go 1.27 release line.

**Rationale:** The supported toolchain must be explicit and continuously
tested.

**Consequences:** Code and dependencies must remain compatible with the
declared minimum version.

### DD-023 — Initial release platforms

**Decision:** The CI runtime matrix targets Linux amd64/arm64, macOS
amd64/arm64, and Windows amd64/arm64. Native runtime CI jobs must pass before
runtime support is considered verified. The matrix covers Go 1.27.x.
Race-detector jobs run on Linux and macOS, not Windows.

**Rationale:** Release support must be based on tested platform behavior.

**Consequences:** A platform is not considered supported solely because
the binary compiles for it.

### DD-024 — External targets require explicit acknowledgement

**Decision:** External-target execution requires a prominent warning and
explicit operator acknowledgement. ERK does not treat `--allow-external`
as authorization or as an indication that production testing is safe.

**Rationale:** Technical permission to connect does not establish legal,
organizational, or operational authorization.

**Consequences:** The operator remains responsible for target authorization
and the risks of testing.

## 10. Deferred capabilities

### DD-025 — CLI Oracle and local process execution are deferred

**Decision:** CLI Oracle and local process execution are excluded from the
MVP and v1.0.0. Any future implementation requires a separate scope
decision and must satisfy Architecture §17. A suite must never enable it
or widen operator permissions.

**Rationale:** Local process execution expands the attack surface and
requires a separately reviewed security boundary.

**Consequences:** No process-execution capability is exposed by the current
CLI. Future process-security requirements remain design constraints, not
implemented capabilities.

## 11. Remaining detailed design work

The following implementation specifications remain subject to focused
design notes and tests:

- concrete Go struct declarations, JSON tags, and field-level optionality
  for contract types and evidence payloads;
- exact IP classification table and custom `DialContext` implementation
  review;
- exact output-directory trust model and platform-specific atomic
  publication tests;
- exact JSON Pointer implementation tests and numeric parser boundary
  tests;
- canonical evidence serializer implementation and permanent digest
  test vectors.

CLI Oracle configuration and process-security tests remain deferred until
a separate scope decision approves local process execution.

These details do not permit changing ownership, lifecycle semantics,
security boundaries, or any accepted decision in this document.

## 12. Change procedure

A proposed change to an accepted decision MUST:

1. identify the decision being changed;
2. document the reason and alternatives;
3. analyze security, compatibility, and evidence implications;
4. add a new Architecture Decision Record;
5. update `ARCHITECTURE.md` and `SPECIFICATION.md` where applicable;
6. update implementation and regression tests;
7. update this document to reference the superseding decision.

Accepted decisions MUST NOT be silently edited to match an implementation
that violates them.
EOF 

cat > docs/DESIGN-DECISIONS.md <<'EOF'
