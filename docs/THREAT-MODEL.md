# Threat Model

Version: 1.0.0-draft
Status: Draft
Scope: Event Reliability Kit (ERK) MVP and v1.0.0

## 1. Purpose

This document describes the security boundaries, threat actors, attack
surfaces, mitigations, and residual risks of Event Reliability Kit (ERK).

ERK is a local-first testing tool for verifying event-processing reliability
in distributed systems. It generates synthetic events, delivers them to
explicitly configured HTTP targets, observes resulting state, evaluates
invariants, and produces evidence reports.

ERK is not a webhook relay, message broker, queue, production monitoring
service, or general-purpose network scanner.

## 2. Security objectives

ERK MUST:

- prevent untrusted suite input from changing operator-controlled security
  policy;
- restrict network access to destinations permitted by the active policy;
- mitigate SSRF and DNS rebinding at connection time;
- bound execution time, response sizes, and resource consumption;
- avoid exposing credentials, sensitive Oracle state, or unredacted response
  data in evidence and reports;
- preserve the distinction between PASS, FAIL, and ERROR;
- avoid executing local processes in the MVP and v1.0.0;
- produce evidence whose integrity and provenance can be checked.

## 3. Scope and assumptions

### 3.1 In scope

This threat model covers:

- suite loading and validation;
- CLI flags and operator permissions;
- HTTP target delivery;
- HTTP Oracle observations;
- DNS resolution and connection establishment;
- redirects, proxies, TLS, and response handling;
- execution limits and cancellation;
- evidence collection and report publication;
- local filesystem artifacts.

### 3.2 Out of scope

The following capabilities are not part of the MVP or v1.0.0:

- CLI Oracle and local process execution;
- SQL Oracle;
- private or internal network target access;
- arbitrary proxy support;
- automatic HTTP redirect following;
- production infrastructure discovery or scanning.

Any future addition that changes these boundaries requires an explicit scope
decision, architecture review, and threat-model update.

### 3.3 Trust assumptions

ERK assumes:

- the operator controls the machine and the ERK executable;
- the operator is responsible for authorization to test configured targets;
- the Go runtime and standard library behave according to their documented
  contracts;
- the local filesystem and operating system are not already compromised;
- target systems may be unreliable, malicious, or incorrectly implemented;
- suite files and target responses are untrusted input.

ERK does not assume that a target hostname, DNS response, HTTP response,
suite file, or remote state observation is trustworthy.

## 4. Assets

The security-relevant assets are:

| Asset | Security requirement |
|---|---|
| Operator security flags | Must not be overridden by suite input |
| Network policy | Must be enforced for every connection |
| Target credentials | Must not appear in reports or diagnostics |
| Oracle state | Must be evaluated in memory and redacted before evidence persistence |
| Suite configuration | Must be strictly validated before execution |
| Evidence snapshot | Must preserve event integrity and avoid sensitive data leakage |
| Report artifacts | Must be bounded and published safely |
| Local filesystem | Must not be used to overwrite arbitrary files |
| Execution resources | Must remain within configured limits |

## 5. Threat actors

### 5.1 Malicious suite author

An attacker may provide a crafted suite intended to:

- exploit parser ambiguities;
- inject unknown or duplicate fields;
- bypass operator permissions;
- request prohibited destinations;
- cause excessive resource consumption;
- manipulate scenario or invariant semantics.

### 5.2 Malicious or compromised target

A target may:

- return malformed or oversized responses;
- delay or stall connections;
- return misleading state;
- expose sensitive information;
- attempt to redirect requests;
- behave differently across retries or concurrent deliveries.

### 5.3 Network attacker

A network attacker may attempt to:

- manipulate DNS responses;
- exploit DNS rebinding;
- redirect connections to prohibited addresses;
- interfere with HTTP or TLS communication;
- exploit proxy configuration or connection reuse.

### 5.4 Local environment attacker

A local attacker may attempt to:

- manipulate environment variables;
- influence filesystem paths;
- replace or interfere with output artifacts;
- exhaust local resources.

Protection against a fully compromised operating system or user account
is outside ERK's security boundary.

## 6. Trust boundaries

### 6.1 Operator to CLI

Operator flags are authoritative.

A suite MUST NOT:

- enable external access;
- disable required external-target confirmation;
- widen network permissions;
- enable deferred process execution;
- supply executable paths or operator-controlled permissions.

### 6.2 Suite to configuration loader

Suite input is untrusted declarative data.

Validation MUST reject:

- unknown fields at schema-defined object levels;
- duplicate JSON object keys;
- malformed or unsupported values;
- invalid limits and incompatible configuration;
- invalid target and invariant definitions.

Validation MUST NOT perform network access, execute processes, or change
operator security policy.

Runtime security checks remain mandatory after validation.

### 6.3 ERK to network

Every network operation MUST enforce the active destination policy.

A hostname that was valid during configuration validation is not sufficient
evidence that a later connection is safe.

DNS results and the actual connected peer MUST be checked at the connection
boundary.

### 6.4 Oracle to evaluator and evidence

The evaluator receives validated Oracle state in memory.

Evidence and reports MUST receive only the approved redacted projection
when disclosure of Oracle state is prohibited.

Raw Oracle state MUST NOT be retained in the evidence snapshot by default.

### 6.5 ERK to filesystem

The CLI composition root owns artifact paths and publication.

Report serialization and filesystem publication are separate operations.
Publication failures MUST be reported explicitly.

## 7. Network threats and mitigations

### 7.1 SSRF

**Threat:** A malicious suite or manipulated hostname causes ERK to contact
loopback, private, link-local, metadata-service, or other prohibited addresses.

**Mitigations:**

- loopback targets are permitted under the default local-only policy;
- external-public mode requires `--allow-external` and explicit
  `--confirm-external` acknowledgement;
- private, internal, link-local, shared-address, multicast, unspecified,
  documentation, benchmarking, reserved, and metadata-service destinations
  remain prohibited;
- all resolved addresses are checked against the active policy;
- the dialer connects to the selected validated numeric IP;
- the actual peer address is checked using `RemoteAddr`;
- environment-configured HTTP proxies are disabled.

### 7.2 DNS rebinding and TOCTOU

**Threat:** DNS answers change between validation and connection, causing
a permitted hostname to resolve to a prohibited address.

**Mitigations:**

- DNS is resolved under the active network policy;
- the selected numeric address is pinned for the connection;
- the actual connected peer is verified;
- DNS and peer validation are repeated for new connections;
- connection reuse is disabled in the MVP.

### 7.3 Redirect abuse

**Threat:** A permitted target redirects ERK to a prohibited destination.

**Mitigation:**

Automatic redirect following is disabled. A 3xx response is treated as
the response to the original request. ERK does not automatically contact
the Location destination.

### 7.4 Proxy bypass

**Threat:** Environment variables redirect requests through an unintended
proxy and bypass destination policy.

**Mitigation:**

The HTTP transport uses `Proxy: nil`. Environment proxy variables cannot
redirect requests around the destination policy.

### 7.5 TLS and hostname confusion

**Threat:** Incorrect TLS configuration permits endpoint impersonation or
breaks hostname verification.

**Mitigation:**

Standard TLS certificate verification is retained. The URL hostname is
preserved for certificate verification and SNI even when the TCP connection
uses a pinned numeric IP.

### 7.6 Malformed and oversized responses

**Threat:** A target returns malformed JSON, oversized bodies, or responses
designed to exhaust memory or processing time.

**Mitigations:**

- response bodies are bounded;
- connection, request, observation, and overall run timeouts are enforced;
- Oracle JSON is validated before evaluation;
- malformed observations produce errors rather than fabricated state.

## 8. Input and configuration threats

### 8.1 JSON ambiguity

**Threat:** Duplicate keys, unknown fields, or parser differences cause
security-relevant configuration to be interpreted inconsistently.

**Mitigations:**

- strict JSON decoding;
- recursive duplicate-key rejection;
- unknown-field rejection;
- rejection of trailing JSON documents;
- explicit suite format versioning.

### 8.2 Resource exhaustion

**Threat:** A suite requests excessive events, deliveries, concurrency,
payload sizes, or execution duration.

**Mitigations:**

- validated global limits;
- scenario-specific constraints;
- bounded payload and response sizes;
- bounded execution duration;
- context cancellation;
- rejection of configurations exceeding supported limits.

### 8.3 Policy manipulation

**Threat:** A suite attempts to grant itself permissions that belong to
the operator.

**Mitigation:**

Operator-controlled permissions are resolved outside suite configuration.
Omitted permissions are denied. Suite input cannot replace or widen
operator-controlled flags.

## 9. Evidence and information disclosure

### 9.1 Sensitive Oracle state

**Threat:** Reports or evidence expose credentials, personal information,
or other sensitive state returned by an Oracle.

**Mitigations:**

- Oracle state is evaluated in memory;
- raw state is redacted before evidence persistence;
- the approved fully redacted projection is
  `{"redacted":true,"reason":"POLICY_RESTRICTED"}`;
- raw Oracle state is not retained in evidence snapshots by default;
- invariant `actual` values derived from Oracle state are redacted before evidence persistence; Suite-authored `expected` values are preserved in evidence and reports and MUST NOT contain secrets;
- failed observations do not contain fabricated state;
- diagnostics must not contain credentials or unredacted response bodies.

### 9.2 Report integrity

**Threat:** Inconsistent JSON and Markdown reports misrepresent the run.

**Mitigations:**

- both formats are built from the same report document;
- the report includes run status and evidence digest;
- evidence snapshots are finalized before report construction;
- encoding errors and publication errors remain distinguishable.

### 9.3 Filesystem publication

**Threat:** Output publication overwrites existing artifacts or leaves
ambiguous partial results.

**Mitigations:**

- artifacts are written through temporary files;
- file permissions are restricted;
- publication uses atomic rename where supported;
- existing artifacts are not silently overwritten;
- partial publication is reported explicitly.

## 10. Deferred process execution

CLI Oracle and local process execution are excluded from the MVP and
v1.0.0.

No suite may enable process execution or supply executable paths.

Any future implementation requires a separate approval and must use
a non-shell process boundary, an operator-controlled absolute executable
allowlist, controlled environment and working directory, bounded output,
bounded duration, and reliable process termination and reaping.

An executable allowlist alone is not a sandbox.

## 11. Residual risks and limitations

The mitigations above reduce risk but do not provide a formally verified
security sandbox.

Residual risks include:

- vulnerabilities in the Go runtime, operating system, or standard library;
- compromise of the operator account or local machine;
- malicious behavior by an authorized target;
- target-side side effects caused by test deliveries;
- inaccurate or incomplete state exposed by an HTTP Oracle;
- filesystem and atomic-rename behavior varying by platform;
- resource contention caused by other local processes;
- operator mistakes when authorizing external targets.

ERK cannot prove that a target is safe to test or that the operator is
authorized to test it.

External-target permission is not production authorization.

## 12. Security testing requirements

Security tests MUST cover, as applicable:

- strict JSON parsing and duplicate-key rejection;
- unknown-field rejection;
- suite attempts to widen operator permissions;
- local-only and external-public destination policy;
- IPv4, IPv6, and IPv4-mapped IPv6 handling;
- mixed public and prohibited DNS answers;
- DNS rebinding across separate connections;
- actual peer mismatch;
- proxy environment variables;
- URL userinfo, malformed ports, encoded hosts, and zone identifiers;
- redirect non-following;
- TLS hostname verification and SNI;
- oversized response bodies;
- connection reuse restrictions;
- timeout and cancellation behavior;
- Oracle-state redaction before evidence persistence;
- report encoding and filesystem publication failures.

Deferred CLI Oracle process-security tests are not v1.0.0 requirements.

## 13. Security review and change management

Any change to the following requires review of this document:

- network destination policy;
- DNS resolution or connection establishment;
- proxy or redirect behavior;
- TLS verification;
- suite parsing and validation;
- execution limits;
- Oracle state handling and redaction;
- evidence serialization;
- filesystem publication;
- introduction of local process execution or a new Oracle type.

Security-relevant changes MUST include regression tests and corresponding
updates to `SPECIFICATION.md` and `ARCHITECTURE.md`.

## 14. Publication boundary

ERK is an independent open-source project.

Public documentation, examples, tests, and reports MUST use synthetic data.
They MUST NOT disclose internal LOG-AI courier systems, tunnel
configurations, routing details, production data, or customer information.
