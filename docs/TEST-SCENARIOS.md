# Test Scenarios

Version: 1.0.0-draft

## 1. Purpose

This document describes the automated test coverage of Event Reliability
Kit (ERK). It maps the principal reliability and security properties to
their test locations.

The document describes tests present in the repository. It does not claim
that a test exists merely because a behavior is specified.

## 2. Test levels

ERK uses the following test levels:

- Unit tests validate domain values, parsing, scenario planning, evaluation,
  evidence lifecycle, and individual transport components.
- Component tests validate HTTP adapter, HTTP Oracle, network policy, and
  report behavior using controlled test dependencies.
- Runner tests validate execution lifecycle and delivery/observation
  semantics through controlled ports.
- Example tests validate vulnerable and safe demonstration handlers.
- CLI tests validate command parsing and user-visible command behavior.

## 3. Reliability scenarios

### 3.1 Duplicate delivery

Expected property:

Repeated delivery of the same logical event MUST preserve its stable
identity. A consumer that implements idempotency MUST NOT apply the same
logical operation more than once.

Coverage:

- `internal/scenarios/duplicate_test.go`
  - repeated delivery steps are planned explicitly;
  - invalid repetition counts and delivery limits are rejected.
- `internal/runner/runner_test.go`
  - `TestRunDuplicateScenario` validates duplicate scenario execution,
    invariant evaluation, and Oracle-state redaction in evidence.
- `examples/vulnerable-vs-safe/main_test.go`
  - `TestLostAckAndRetry` exercises the demonstration's lost-ack/retry
    behavior.

### 3.2 Out-of-order delivery

Expected property:

The scenario MUST express a delivery order that differs from the logical
event order. A consumer that requires ordered application MUST preserve
the required sequence or expose the violation through observed state.

Coverage:

- `internal/scenarios/out_of_order_test.go`
  - explicit delivery order is planned;
  - invalid delivery orders and wrong scenario types are rejected.
- `examples/vulnerable-vs-safe/main_test.go`
  - `TestOutOfOrderHandling` checks vulnerable and safe demonstration
    behavior.

The current test inventory does not contain a dedicated
`TestRunOutOfOrderScenario` in `internal/runner`.

### 3.3 Ambiguous acknowledgement

Expected property:

If an operation may have been applied but its acknowledgement is lost,
the delivery outcome MUST remain distinguishable from a proven
non-transmission. A retry MUST NOT erase the original unknown outcome.

Coverage:

- `internal/scenarios/ambiguous_ack_test.go`
  - two attempts for the same event are planned;
  - insufficient delivery limits and invalid scenario types are rejected.
- `internal/runner/runner_test.go`
  - `TestRunAmbiguousAckPreservesUnknownOutcomeAfterRetry` checks
    preservation of the unknown outcome after retry.
- `internal/adapter/http/adapter_test.go`
  - cancellation after transmission is represented as an unknown outcome;
  - a pre-cancelled context is represented as not sent.

### 3.4 Concurrent processing

Expected property:

The scenario MUST produce bounded concurrent delivery attempts. The
Runner MUST measure actual client-side overlap and reject insufficient
overlap rather than treating a planned concurrency group as proof of
concurrent execution.

Coverage:

- `internal/scenarios/concurrent_test.go`
  - bounded concurrency groups and threshold validation.
- `internal/runner/runner_test.go`
  - `TestRunConcurrentScenarioMeasuresRealOverlap`;
  - `TestRunConcurrentScenarioRejectsInsufficientOverlap`;
  - `TestRunConcurrentScenarioRejectsWorkerLimitExceeded`;
  - `TestRunConcurrentScenarioCancellationWaitsForWorkers`.
- `internal/evidence/collector_concurrency_lifecycle_test.go`
  - measured overlap is checked against delivery intervals;
  - fabricated measurements are rejected;
  - insufficient overlap is accepted only with the appropriate error
    status;
  - skipped and started scenario lifecycle constraints are validated.
- `examples/vulnerable-vs-safe/main_test.go`
  - `TestConcurrentRequestsTrackOverlap` checks overlap in the example
    handlers.

The overlap measurement proves client-side request interval overlap. It
does not independently prove the internal execution order or concurrency
of operations inside the target system.

## 4. Configuration and input validation

Coverage:

- `internal/config/json_strict_test.go`
  - strict JSON decoding and number preservation.
- `internal/config/load_test.go`
  - file loading, missing paths, size limits, and duplicate-key errors.
- `internal/config/decode_suite_test.go`
  - valid suite decoding, invalid input, unsupported versions, and
    out-of-range limits.
- `internal/config/load_suite_digest_test.go`
  - source digest generation and oversized-file rejection.
- `internal/model/json_value_test.go`
  - duplicate keys, trailing JSON, invalid UTF-8, numeric normalization,
    canonical object ordering, explicit null, defensive copies, and
    input-size limits.

## 5. Invariant evaluation

Coverage:

- `internal/evaluator/evaluate_test.go`
  - supported operators;
  - exact numeric comparison;
  - object equality independent of key order;
  - distinction between missing values and explicit null;
  - missing observations;
  - duplicate invariant identifiers.
- `internal/model/invariants_test.go`
  - operator validity, JSON Pointer validation, invariant construction,
    existence semantics, and result validation.
- `internal/evidence/invariant_payload_test.go`
  - JSON Pointer and invariant-evaluation evidence validation.

## 6. Evidence integrity and lifecycle

Coverage:

- `internal/evidence/canonical_test.go`
  - exact number preservation, explicit null, absent optional fields,
    deterministic event canonicalization.
- `internal/evidence/collector_test.go`
  - run lifecycle, append ordering, sequence assignment, elapsed time,
    and event context validation.
- `internal/evidence/collector_delivery_test.go`
  - duplicate steps, unfinished deliveries, and scenario counters.
- `internal/evidence/collector_observation_test.go`
  - target identifiers and independent observation phases.
- `internal/evidence/collector_required_observations_test.go`
  - required observation validation.
- `internal/evidence/collector_finalize_test.go`
  - snapshot finalization, atomic failure behavior, and event limits.
- `internal/evidence/snapshot_test.go`
  - defensive copying.
- `internal/evidence/envelope_test.go`
  - evidence context copying and invalid construction.
- `internal/evidence/overlap_test.go`
  - overlap calculation and invalid input rejection.
- `internal/evidence/scenario_plan_test.go`
  - defensive copies, invalid references, and concurrency group validation.

## 7. HTTP transport and network security

### HTTP adapter

`internal/adapter/http/adapter_test.go` covers:

- successful delivery;
- unknown targets;
- HTTP error responses as received responses;
- oversized responses;
- invalid network modes and overflowing limits;
- restricted headers and header injection;
- safe headers;
- cancellation and not-sent semantics.

### HTTP Oracle

`internal/oracle/http/oracle_test.go` covers:

- successful JSON observations;
- ERK and additional headers;
- HTTP error responses;
- invalid JSON and oversized responses;
- request timeout and context cancellation;
- unknown targets;
- redirect rejection;
- absence of retries;
- invalid configuration identifiers.

### Network policy

`internal/netpolicy` tests cover:

- destination parsing and IP validation;
- DNS resolution and IP literals;
- resolution on every connection;
- DNS rebinding rejection;
- actual remote-IP mismatch and connection closure;
- cancelled contexts and incompatible address families;
- restrictive HTTP client configuration.

## 8. Runner lifecycle and failure handling

`internal/runner/runner_test.go` covers:

- rejection of nil ports and invalid requests;
- duplicate scenario execution;
- delivery failures;
- ambiguous acknowledgement and retry;
- Oracle failures;
- measured and insufficient concurrent overlap;
- worker limits;
- cancellation and worker completion.

## 9. CLI and reporting

### CLI

Tests in `cmd/erk` cover:

- run flag parsing;
- usage errors;
- invalid and missing suite files;
- valid suite validation;
- list and describe commands;
- version output;
- `TestRunCommandWritesReports` exercises the complete CLI run command
  against a local HTTP test server;
- duplicate event delivery and final state observation through HTTP Oracle;
- successful scenario and invariant results in the generated JSON report;
- JSON and Markdown report creation;
- restrictive `0600` permissions on generated report files.

### Reports

`internal/report/report_test.go` covers:

- JSON report construction and serialization;
- Markdown table-cell escaping.

## 10. Deferred test scope

CLI Oracle and local process execution are deferred and are not part of
the MVP or v1.0.0. Their process-execution security tests are therefore
also deferred.

SQL Oracle is outside the current MVP scope.

## 11. Running the test suite

Run all package tests:

    go test ./...

Run tests without relying on cached results:

    go test -count=1 ./...

Run the race detector:

    go test -race ./...

Run static analysis:

    go vet ./...

Check formatting:

    test -z "$(gofmt -l cmd internal examples)"

## 12. Coverage limitations

Passing tests establish the properties exercised by those tests. They do
not prove correctness for every target implementation, network topology,
operating system, or failure mode.

In particular:

- client-side overlap does not prove internal target-side concurrency;
- demonstration handlers are synthetic examples, not production systems;
- HTTP response receipt does not prove business-level operation success;
- deferred capabilities have no MVP implementation or test coverage;
- test success does not replace review of security-sensitive changes.

The test inventory and this document MUST be updated together when
coverage changes.
