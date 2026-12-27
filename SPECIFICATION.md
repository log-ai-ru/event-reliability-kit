# Event Reliability Kit — Specification

**Project:** Event Reliability Kit (ERK)  
**Organization:** LOG-AI (`log-ai-ru`)  
**Repository:** `event-reliability-kit`  
**Status:** Approved
**Specification version:** 0.2.0  
**Implementation language:** Go  
**Dependencies:** Go standard library only  
**License:** MIT (subject to repository-level confirmation)

---

## 1. Purpose

Event Reliability Kit (ERK) is an open-source toolkit for testing the correctness of event processing in applications and distributed integrations.

ERK executes controlled, reproducible event-delivery scenarios and evaluates the resulting application state against explicitly declared invariants.

It is intended to expose defects that ordinary request/response tests can miss, including:

- duplicate business effects caused by repeated delivery;
- stale state caused by out-of-order events;
- duplicate effects after an uncertain acknowledgement;
- race conditions caused by concurrent processing.

ERK focuses on **business-state correctness under delivery uncertainty**. It does not attempt to guarantee delivery, prove an application correct in all possible executions, or replace production observability and resilience engineering.

ERK is a test tool. It is not a message broker, event queue, webhook relay, workflow engine, production monitoring platform, or event-processing service.

## 2. Design principles

1. **Test outcomes, not assumptions.** A successful HTTP response is not proof of correct business processing.
2. **Observe application state.** Evaluate declared invariants against state returned by an independently configured oracle.
3. **Make experiments reproducible.** Use explicit scenario parameters, deterministic synthetic data, bounded execution, and recorded evidence.
4. **Separate concerns.** Event generation, scenario execution, transport, state observation, invariant evaluation, and reporting have distinct responsibilities.
5. **Make uncertainty explicit.** Do not infer that an operation committed merely because a request timed out or a connection closed.
6. **Keep behavior inspectable.** No hidden retries, implicit scenario changes, or undocumented execution behavior.
7. **Secure by default.** Restrict network access, process execution, data exposure, and resource consumption.
8. **Keep the product deliberately small.** Prefer a few well-defined scenarios over a generic distributed-systems testing framework.
9. **Minimize operational dependencies.** No mandatory external services or third-party Go modules.
10. **Document limitations honestly.** Reports and documentation must distinguish observed facts from inferred or unknown outcomes.

## 3. Scope

### 3.1 MVP capabilities

The MVP includes:

1. Declarative synthetic event definitions in suites and stable event identity.
2. Configurable HTTP event delivery.
3. Four scenarios: `duplicate`, `out-of-order`, `ambiguous-ack`, and `concurrent`.
4. HTTP target adapter.
5. HTTP state oracle.
6. CLI state oracle is deferred and is not part of the MVP.
7. Initial and final state observations.
8. Declarative invariant evaluation.
9. Strict suite configuration and validation.
10. JSON and Markdown evidence reports generated from one evidence model.
11. A local vulnerable-versus-safe demonstration.
12. Automated unit, scenario, integration, concurrency, and security tests.

### 3.2 Explicitly out of scope for the MVP

- CLI state oracle and local process execution.

- SQL/database oracle.
- Kafka, RabbitMQ, Redis Streams, or other broker-specific adapters.
- Queue or broker implementation.
- Webhook relay functionality.
- Production monitoring, tracing, or alerting.
- Distributed deployment of ERK workers.
- Cloud provisioning or infrastructure management.
- Automatic remediation.
- Arbitrary scripting, user plugins, or code loaded from suites.
- Automatic retry policies in the generic runner.
- Claims of exhaustive verification or formal proof of application correctness.
- Third-party Go dependencies.

New transports and oracles may be considered later, but must be justified by a concrete use case and must not weaken the security model or turn the MVP into a universal framework.

## 4. Terminology and result boundaries

The implementation and documentation must use these terms consistently.

- **Logical event:** One business event, identified by a stable `event_id`.
- **Delivery attempt:** One attempt to deliver a logical event, identified by a unique `delivery_id`.
- **Target:** The application endpoint receiving events.
- **Adapter:** The component that performs delivery to the target.
- **Oracle:** An independent mechanism that reads application state.
- **Observation:** A timestamped state snapshot returned by an oracle.
- **Invariant:** A declared condition that must hold in an observation.
- **Scenario:** A controlled sequence of delivery attempts and fault conditions.
- **Transport outcome:** What ERK observed at the HTTP/connection level.
- **Business outcome:** What the oracle observed about application state.

Transport outcome and business outcome are separate dimensions. A transport error can coexist with a committed business operation. An HTTP 2xx response can coexist with an incorrect business state.

ERK must not silently convert an unknown outcome into success or failure.

## 5. Supported scenarios

### 5.1 Duplicate delivery

**Scenario ID:** `duplicate`

**Purpose:** Verify that repeated delivery of the same logical event does not create unintended duplicate business effects.

Requirements:

- Repeated attempts use the same `event_id`.
- Every attempt receives a new `delivery_id`.
- The number and order of attempts are explicit scenario parameters.
- The runner does not add retries beyond those declared by the scenario.
- The final business state is evaluated through the configured oracle.

Example invariant: exactly one payment record exists for a synthetic payment event after multiple delivery attempts.

The scenario does not prescribe how an application implements idempotency.

### 5.2 Out-of-order delivery

**Scenario ID:** `out-of-order`

**Purpose:** Verify application behavior when related events arrive in an order different from their logical sequence.

Requirements:

- Logical sequence/version information is explicit in the synthetic event data.
- Delivery order is explicitly defined by the scenario.
- The report records logical order and actual delivery order.
- The expected final state is expressed through invariants.

ERK does not prescribe whether an application rejects, defers, buffers, reorders, or otherwise handles stale events. The application contract determines the expected result.

### 5.3 Ambiguous acknowledgement

**Scenario ID:** `ambiguous-ack`

**Purpose:** Evaluate application behavior when a request may have been processed but the client did not receive a reliable acknowledgement.

The scenario must distinguish at least:

- failure before the request is sent;
- request sent, but processing outcome unknown to the client;
- acknowledgement received.

A timeout, reset, or closed connection is **not proof** that the server committed or did not commit the operation.

For the self-contained demonstration, a controlled server-side fault-injection mode must be provided that:
1. processes and commits the synthetic operation;
2. deliberately withholds or drops the acknowledgement;
3. allows the scenario to retry the same logical event using a new delivery ID;
4. exposes state through the independent oracle.

This controlled demonstration can establish that the operation committed before acknowledgement loss because the demo controls the fault point.

For arbitrary black-box HTTP targets, ERK may create an uncertain client-observed outcome, but must not claim that the operation committed. Any subsequent delivery must be explicitly configured by the scenario. The report must preserve the uncertainty.

### 5.4 Concurrent delivery

**Scenario ID:** `concurrent`

**Purpose:** Verify application behavior when multiple deliveries of the same logical event are processed concurrently.

Requirements:

- The scenario defines the number of concurrent delivery attempts.
- All attempts share the same `event_id` and have distinct `delivery_id` values.
- A start barrier releases the attempts as a coordinated group.
- The runner records each attempt's start and completion times.
- The report records whether delivery intervals actually overlapped.
- If the intended overlap was not achieved, the run must report that concurrency evidence was insufficient; it must not silently present the run as a valid concurrency test.
- Final business state is evaluated through the configured oracle.

Launching multiple goroutines alone is not sufficient evidence of concurrent processing by the target. ERK can establish overlap in client-side delivery intervals; it cannot, without target-side instrumentation, prove the exact internal scheduling of application code.

## 6. Event and delivery model

Every logical event has a stable `event_id`.

Every delivery attempt has a unique `delivery_id`.

A repeated delivery preserves `event_id` and creates a new `delivery_id`.

The event model must support synthetic metadata needed by scenarios, including logical sequence/version information where relevant.

Requirements:

- IDs must be generated safely and must not collide within a run.
- Synthetic data must be deterministic when a seed is supplied.
- A report must include enough event and delivery metadata to reconstruct the scenario sequence.
- Examples and built-in fixtures must not require production data, customer records, or real credentials.
- ERK must not interpret an event ID as an authentication credential.

## 7. Suite configuration

Test suites use a declarative `suite.json` format.

The suite format must include an explicit `version` field, independent of the ERK binary version and report schema version.

The suite may describe:

- suite metadata;
- target adapter configuration;
- oracle configuration;
- execution and resource limits;
- synthetic event definitions;
- scenario selection and parameters;
- expected invariants;
- network security permissions required by the run.

Configuration requirements:

- Parsing must reject unknown fields.
- Missing required fields, invalid values, unsupported operators, duplicate invariant IDs, and invalid scenario parameters must be rejected.
- Numeric values must be parsed and compared without lossy coercion.
- Missing paths and explicit JSON `null` must have distinct, documented semantics.
- Object and array equality semantics must be defined and tested.
- Path syntax and escaping rules must be documented.
- All resource limits must have safe defaults and enforceable maximums.
- Suite files must never supply arbitrary executable paths, shell commands, or scripts.
- Secrets must not be stored directly in committed suite files or included in reports.

A suite is untrusted input. Validation must occur before network requests or process execution.

## 8. Invariants

Invariants express conditions that must hold in an observed application state.

Each invariant contains:

- a unique identifier;
- a state path;
- a comparison operator;
- an expected value when required by the operator.

MVP operators:

| Operator | Meaning |
|---|---|
| `eq` | Equal |
| `neq` | Not equal |
| `gt` | Greater than |
| `gte` | Greater than or equal |
| `lt` | Less than |
| `lte` | Less than or equal |
| `exists` | Path exists |

The specification and implementation must define:

- behavior when a path is missing;
- behavior when a path exists with JSON `null`;
- supported types for ordered comparisons;
- whether equality is type-sensitive;
- equality behavior for arrays and objects;
- errors caused by invalid or malformed paths.

An invariant is evaluated only against a successfully obtained observation. An unavailable or malformed observation produces `ERROR`, not an invariant `FAIL`.

## 9. State oracles

Oracles are independent of target adapters. A target adapter delivers events; an oracle observes application state. The same component must not be assumed to prove both delivery and business correctness.

### 9.1 HTTP Oracle

The HTTP Oracle obtains state from a configured HTTP endpoint.

It must support:

- explicit endpoint configuration;
- bounded request duration;
- bounded response size;
- strict response parsing;
- explicit error reporting;
- the same network destination security policy as the target adapter.

The HTTP Oracle must not become an unrestricted HTTP client.

### 9.2 CLI Oracle (deferred)

CLI Oracle is not implemented and is not part of the MVP or v1.0.0 scope. The following requirements are retained as mandatory design constraints for any future implementation.

Security requirements:

- executable allowlist configured outside the suite file;
- no shell interpreter or shell command string;
- executable path and arguments handled as separate values;
- no arbitrary executable or arguments supplied by an untrusted suite;
- bounded execution time and output size;
- controlled environment variables and working directory;
- process cancellation and cleanup;
- clear documentation that an allowlist is not a complete operating-system sandbox.

Any future CLI Oracle implementation must be restricted to trusted local configurations and trusted operators. It must never be enabled implicitly by a suite.

### 9.3 SQL Oracle

SQL Oracle is deferred and is not part of the MVP.

## 10. Execution lifecycle

A run follows this lifecycle:

1. Parse and strictly validate the suite.
2. Validate execution limits and security permissions.
3. Validate target and oracle destinations.
4. Obtain the initial application-state observation.
5. Generate or load deterministic synthetic events.
6. Execute the selected scenario exactly as configured.
7. Record delivery attempts, timings, transport outcomes, and fault events.
8. Obtain the final application-state observation.
9. Evaluate invariants against the final observation and, where explicitly configured, compare initial and final state.
10. Generate JSON and Markdown evidence reports from the same internal evidence model.

The initial observation is mandatory for the MVP. It must be preserved in the report and must not be silently substituted with an empty state.

The runner performs no hidden automatic retries. Repeated delivery is controlled by the scenario definition.

If initial observation, final observation, or required evidence cannot be obtained reliably, the run must not be reported as `PASS`.

## 11. Result model

Every run has one overall status:

### PASS

The required observations and evidence were obtained, the scenario's execution requirements were met, and all declared invariants passed.

### FAIL

The required observations were obtained and evaluated, but one or more declared invariants failed, or a defined scenario requirement was demonstrably violated.

### ERROR

ERK could not reliably execute or evaluate the experiment. Examples include invalid configuration, security-policy rejection, unavailable oracle, malformed observation, insufficient concurrency evidence, or an execution failure that prevents a valid conclusion.

The report must preserve separate fields for:

- overall run status;
- scenario execution status;
- each delivery's transport outcome;
- oracle observation status;
- each invariant result.

A transport failure alone does not automatically mean business failure. An HTTP 2xx response never automatically means `PASS`. An unknown business outcome must remain explicitly unknown.

## 12. Evidence and reporting

The MVP generates:

- machine-readable JSON report;
- human-readable Markdown report.

Both formats must be generated from one internal evidence model.

Reports must include, where applicable:

- report schema version;
- ERK version;
- run identifier;
- suite identifier and suite version;
- scenario and parameters;
- execution limits and relevant security mode;
- random seed;
- start and finish timestamps;
- initial state observation;
- logical event sequence;
- delivery IDs and attempt order;
- delivery start and completion times;
- target responses and transport errors;
- fault-injection events and their exact supported meaning;
- concurrency-overlap evidence;
- final state observation;
- invariant definitions and results;
- overall PASS, FAIL, or ERROR status;
- explicit unknown or unavailable outcomes.

Report schema versioning must be independent of suite configuration versioning and ERK binary versioning.

Equivalent recorded evidence must produce semantically equivalent reports. Volatile metadata such as timestamps and run identifiers may differ. Deterministic serialization rules must be documented if byte-for-byte reproducibility is claimed.

Reports are evidence, not cryptographic proof that the target behaved correctly in every execution. Report content must be treated as potentially untrusted data when rendered or shared.

### 12.1 Sensitive data handling

- Synthetic data is the default.
- Credentials, authorization headers, cookies, and secret values must not be recorded.
- Header capture must use an explicit safe allowlist, not a denylist alone.
- Configurable redaction must be applied before writing reports.
- Report output must be bounded.
- Documentation must warn that oracle state may itself contain sensitive data.
- The operator is responsible for ensuring that observed state is safe to store and share.

## 13. Security model

ERK can send requests and execute local observation programs. A malicious or incorrectly configured suite could therefore cause network access, resource exhaustion, or local process execution. Security controls apply to the entire run, not only to one HTTP client.

### 13.1 Network destination policy

Default policy:

- loopback targets are allowed by default;
- non-loopback destinations are denied unless explicitly permitted;
- `--allow-external` permits public internet destinations only;
- private, link-local, loopback, multicast, unspecified, and reserved destinations remain blocked under `--allow-external`;
- private/internal network destinations remain blocked in the MVP, including when `--allow-external` is enabled;
- cloud metadata and other sensitive infrastructure endpoints must remain blocked by default.

The exact address classification rules must be implemented and tested for IPv4 and IPv6, including IPv4-mapped IPv6 addresses.

### 13.2 DNS and connection security

Destination validation must protect against DNS rebinding and time-of-check/time-of-use gaps.

Requirements:

- resolve and validate all candidate addresses;
- validate the actual IP address used for each connection;
- ensure the connection is made to a validated address rather than performing an unchecked second resolution;
- revalidate every new connection;
- reject a hostname if its resolution includes prohibited addresses, unless a documented safe policy explicitly permits a narrower behavior;
- do not rely only on a preliminary DNS lookup;
- apply the same rules to target and HTTP Oracle requests.

### 13.3 Redirects

Automatic redirects are disabled by default.

If redirect support is implemented, every redirect destination must be parsed and validated under the same network policy before following it. Redirects to prohibited addresses must be rejected. Redirect count must be bounded.

### 13.4 HTTP and resource limits

The implementation must enforce:

- connection and request timeouts;
- observation acquisition timeout;
- response body limits;
- bounded request body sizes;
- bounded Oracle observation sizes;
- bounded redirect count;
- bounded concurrency;
- maximum number of scenarios per run;
- maximum number of events per run;
- maximum number of delivery attempts;
- total run deadline;
- bounded oracle output;
- bounded report size;
- context cancellation and cleanup.

All limits MUST have explicit effective values in the normalized run configuration. Defaults MUST be applied before execution. The effective configuration MUST be included in run evidence.

### 13.5 Local process execution

Any future CLI Oracle implementation must follow the restrictions in Section 9.2. Suite configuration must never be able to invoke a shell or choose an arbitrary executable.

### 13.6 Operator safety

ERK must clearly warn that running tests against a real external target can create or modify business data, trigger downstream workflows, send notifications, or incur costs.

The default examples use only local synthetic services. External target testing requires explicit operator action and permission. ERK is not intended to be run against production systems by default.

## 14. Demonstration

The repository includes a self-contained demonstration at:

`examples/vulnerable-vs-safe/`

It contains:

- an intentionally vulnerable event handler;
- a corrected event handler;
- synthetic test data;
- example suite configurations;
- controlled fault injection for the ambiguous-ack scenario;
- instructions to run both implementations locally.

The demonstration must run without Docker, databases, brokers, cloud services, or external infrastructure.

The vulnerable implementation must exhibit the specific defect targeted by each relevant scenario. The safe implementation must pass the corresponding declared invariants.

The demonstration must explain that the safe implementation is an example of handling the selected cases, not a universal proof of correctness.

## 15. Technology and compatibility

- Implementation language: Go.
- Go standard library only; no third-party Go module dependencies.
- No mandatory external services.
- Cross-platform support must be explicitly declared.
- The minimum supported Go version must be selected based on APIs used and the support policy at release time, documented in `go.mod` and user documentation.
- CI must test the declared Go version and supported operating systems where practical.
- Cross-compilation alone must not be described as runtime testing on a platform.

The initial release target matrix must be documented before v1.0.0.

## 16. CLI requirements

The command-line application is named `erk`.

The CLI must provide commands for:

- validating a suite without executing it;
- running a suite;
- listing or describing supported scenarios;
- displaying version information.

Exact command syntax, exit codes, and output behavior must be defined in the architecture and CLI documentation before implementation is considered complete.

CLI output and process exit codes must distinguish successful runs, invariant failures, and execution errors.

## 17. Testing and quality requirements

The project must include:

- unit tests;
- scenario tests;
- integration tests using local synthetic handlers;
- strict configuration validation tests;
- invariant evaluator tests;
- HTTP destination-policy tests;
- DNS rebinding and connection-validation tests;
- redirect tests;
- IPv4 and IPv6 tests;
- request/response and resource-limit tests;
- CLI Oracle security tests are deferred until that capability is explicitly approved and implemented.
- report redaction tests;
- ambiguous-ack fault-injection tests;
- concurrency overlap and race tests.

Required validation commands:

- `go test ./...`
- `go test -race ./...`
- `go vet ./...`

CI must run the applicable checks on the declared support matrix. Documentation must distinguish tests actually executed from platforms merely cross-compiled.

Passing automated tests does not establish the absence of all security vulnerabilities. Security claims must remain proportional to the tests and review performed.

## 18. Documentation requirements

The repository must provide:

- English `README.md`;
- Russian `README.ru.md`;
- English and Russian specification;
- architecture documentation;
- design decisions and rationale;
- threat model and security limitations;
- scenario reference;
- suite configuration reference;
- report format reference;
- limitations and non-goals;
- local demonstration instructions;
- contribution and release guidance.

English and Russian documents must describe the same behavior. When one language version changes, the corresponding version must be updated in the same change or explicitly marked as awaiting synchronization.

Code identifiers and source comments are in English. Documentation may be bilingual.

## 19. Definition of Done

The MVP is complete only when:

1. All four scenarios have documented, reproducible semantics.
2. Duplicate and out-of-order scenarios produce the expected evidence.
3. Ambiguous acknowledgement distinguishes controlled post-commit acknowledgement loss from an unknown black-box outcome.
4. Concurrent delivery uses a start barrier and records actual client-side interval overlap.
5. Initial and final observations are captured and reported.
6. Invariants are evaluated against actual oracle observations.
7. PASS, FAIL, and ERROR have tested, unambiguous semantics.
8. JSON and Markdown reports are generated from the same evidence model.
9. Sensitive data is not emitted by default; report redaction requirements and tests cover all emitted evidence and report fields.
10. HTTP network security requirements are implemented and tested. Local process-execution security is deferred with the CLI Oracle and is not an MVP completion requirement.
11. Resource limits and cancellation are enforced.
12. Vulnerable and safe demonstrations behave as documented.
13. English and Russian documentation match the implementation.
14. CI checks pass on the declared support matrix.
15. Release binaries build for declared targets.
16. No known critical defects remain unresolved.
17. Release notes state tested platforms, known limitations, and any remaining security caveats.

## 20. Project boundaries and intellectual property

ERK is an independent, generic open-source project.

The project must not include or disclose:

- internal LOG-AI systems or source code;
- proprietary courier or event-transport implementations;
- production network topology, routes, or tunnel configurations;
- internal cloud, server, or access-control configurations;
- customer data, credentials, or operational logs;
- confidential implementation details or trade secrets.

Examples must be independently implemented using synthetic data and generic patterns. Similarity to a general engineering problem does not authorize copying proprietary implementation details.

All contributions published under the LOG-AI organization must have clear rights and authorization for open-source release.

## 21. Project governance

Repository: `log-ai-ru/event-reliability-kit`

The project is maintained as a focused engineering utility. Scope expansion requires an explicit design decision documenting:

- the user problem being solved;
- why the capability belongs in ERK;
- security and maintenance implications;
- compatibility and documentation impact;
- why it cannot remain out of scope.

The project must not claim to be a universal reliability standard, formal verification system, or proof of distributed-system correctness.
