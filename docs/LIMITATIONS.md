# Limitations

Version: 1.0.0-draft

## 1. Purpose

This document describes the current scope boundaries and known limitations
of Event Reliability Kit (ERK).

ERK is a reliability testing tool. It is not a formal verification system,
a production monitoring platform, or a proof that a target system is correct
under every possible execution.

## 2. Scope of the MVP

The MVP supports:

- synthetic declarative event definitions in suite files;
- stable logical event identity;
- HTTP event delivery;
- HTTP state observation;
- four scenarios: `duplicate`, `out-of-order`, `ambiguous-ack`,
  and `concurrent`;
- declarative invariant evaluation;
- append-only evidence collection;
- JSON and Markdown reports.

The MVP does not include:

- CLI Oracle or local process execution;
- SQL Oracle;
- message broker or queue integration;
- webhook relay functionality;
- production event capture or replay;
- integrations with private LOG-AI infrastructure.

## 3. Target-system limitations

### 3.1 HTTP boundary

ERK interacts with targets through HTTP. It does not instrument the target
application, database, runtime, or internal message-processing pipeline.

An HTTP response confirms only that a response was received. It does not
prove that the intended business operation succeeded.

A state Oracle provides an observation at a particular point in time.
It does not expose every internal state transition or prove that no
unobserved side effect occurred.

### 3.2 Oracle semantics

The HTTP Oracle reads JSON state exposed by the configured target.

The correctness and completeness of that state depend on the target's
observation endpoint. ERK cannot independently establish that the endpoint
returns authoritative business state.

Oracle observations are subject to configured timeouts and response-size
limits. A failed or unavailable observation can prevent invariant evaluation
from establishing the expected result.

Acquired Oracle state is redacted before evidence persistence. Consequently,
the evidence report does not retain the raw observed state by default.

## 4. Scenario limitations

### 4.1 Duplicate delivery

The duplicate scenario checks the behavior produced by repeated delivery
of the same logical event. It does not prove idempotency for every possible
event, payload, retry policy, or persistence failure.

### 4.2 Out-of-order delivery

The scenario planner can express an explicit delivery order that differs
from logical event order. The demonstration tests exercise vulnerable and
safe handler behavior.

The current test inventory does not contain a dedicated Runner test named
`TestRunOutOfOrderScenario`. Planner and demonstration coverage must not be
misrepresented as a dedicated Runner-level out-of-order test.

### 4.3 Ambiguous acknowledgement

The ambiguous-ack scenario models uncertainty when an operation may have
been applied but its acknowledgement is unavailable.

ERK distinguishes an unknown outcome from a proven non-transmission.
It cannot determine whether an operation was committed when the target
provides no authoritative observation that resolves the uncertainty.

A retry can therefore leave the experiment in an error state even when
the final observed business state satisfies an invariant.

### 4.4 Concurrent processing

ERK measures overlap between client-side delivery intervals.

This establishes that requests overlapped from the Runner's perspective.
It does not prove that the target executed the corresponding business
operations concurrently internally. The target may serialize, queue,
defer, or otherwise coordinate those operations.

The configured worker and duration limits also bound the concurrency
that ERK can generate.

## 5. Network and security boundaries

ERK applies destination validation and restrictive HTTP transport settings
to reduce SSRF and DNS rebinding risks.

These controls do not make arbitrary external targets trustworthy.
An explicitly permitted public destination may still be malicious,
misconfigured, unavailable, or operationally sensitive.

External targets require explicit operator permission and confirmation.
That acknowledgement does not override restrictions on private, reserved,
or otherwise prohibited destinations.

ERK does not guarantee that a permitted target is safe to test or that
the generated traffic is harmless to its application.

Operators remain responsible for authorization, target selection,
rate and resource limits, and the consequences of running experiments.

## 6. Evidence and reporting limitations

Evidence records the execution events and observations collected by ERK.
It is not a complete trace of the target's internal execution.

The evidence digest detects changes to the canonical evidence representation.
It does not independently prove who produced the evidence or provide
a digital signature or trusted timestamp.

Raw Oracle state is redacted before evidence persistence. This protects
observed state from being copied into evidence by default, but it also
means that reports cannot reproduce the full raw Oracle response.

JSON and Markdown reports represent the same finalized execution evidence.
Markdown is intended for human review; JSON is the machine-readable
representation.

Report generation and publication can fail independently of experiment
execution. A publication failure must not be interpreted as a successful
artifact write.

## 7. Configuration and reproducibility

Suite files are validated as untrusted declarative input. Validation
does not execute suite-supplied code or change operator security policy.

A seed can make supported generation and planning decisions repeatable.
It does not guarantee identical wall-clock timing, network scheduling,
target responses, or external system behavior across runs.

A reproducible suite does not imply a reproducible target environment.

## 8. Deferred capabilities

### 8.1 CLI Oracle

CLI Oracle and local process execution are deferred. They are not part of
the MVP or v1.0.0 acceptance criteria.

No suite may enable process execution or supply executable paths or
permissions for a future implementation.

### 8.2 SQL Oracle

SQL Oracle is deferred. The MVP does not provide direct database observation
or database-specific consistency guarantees.

## 9. Platform and release limitations

The CI platform targets are documented in `DESIGN-DECISIONS.md`.

Release artifacts have been published, but artifact availability and native
runtime validation are separate guarantees. Platform support is not
established solely by a successful build on the development machine or by
cross-compilation. The CI runtime matrix covers Linux amd64/arm64, macOS
amd64/arm64, and Windows amd64/arm64 on native runners. Until the corresponding
native CI jobs pass, these platforms must be treated as runtime-validation
targets rather than as fully verified runtime support.

## 10. Operational responsibility

ERK is designed for authorized testing with synthetic data.

Before running an experiment, operators must:

- verify that they are authorized to test the target;
- use non-production or otherwise approved environments where possible;
- review suite limits and target configuration;
- explicitly acknowledge external target use when applicable;
- protect generated reports and evidence as potentially sensitive artifacts.

ERK does not replace operational change control, backups, monitoring,
incident response, or target-specific safety review.

## 11. Updating this document

This document MUST be updated when implementation changes alter a stated
scope boundary, limitation, or deferred capability.

Claims about implemented behavior MUST be supported by implementation
and tests. A limitation MUST NOT be removed merely because a future
capability is planned.
