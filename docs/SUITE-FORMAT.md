# Suite JSON Format

Version: 1.0.0-draft

## 1. General rules

A suite is untrusted declarative input. It MUST NOT execute code, start
processes, contact targets, or change operator security policy during
validation.

The root value MUST be a JSON object.

Unknown fields MUST be rejected at every schema-defined object level.
Duplicate JSON object keys MUST be rejected at every nesting level.
A suite MUST contain exactly one JSON document.

Numbers MUST retain their original JSON representation. Lossy conversion
through floating-point values is prohibited.

## 2. Root structure

The root object contains the following fields:

| Field | Type | Purpose |
|---|---|---|
| `version` | string | Suite format version |
| `metadata` | object | Suite identity and descriptive metadata |
| `targets` | array | Systems under test |
| `oracle` | object | State observation configuration |
| `limits` | object | Global resource limits |
| `execution` | object | Global scenario and attempt limits |
| `events` | array | Synthetic logical events |
| `scenarios` | array | Scenario definitions and parameters |
| `invariants` | array | Expected state invariants |

All root fields are required unless a later section explicitly defines
an optional field.

## 3. Metadata

The required `metadata` object MUST contain:
- `id`: non-empty string, at most 128 bytes, with no leading or
  trailing whitespace. It maps to `model.SuiteID`;
- `name`: non-empty string, at most 256 bytes;
- `description`: optional string, at most 4096 bytes.

Unknown fields MUST be rejected.

## 4. Targets

The required root `targets` field MUST be a non-empty array.

Each target object MUST contain:
- `id`: non-empty string, unique within the suite;
- `url`: non-empty absolute HTTP or HTTPS URL;
- `method`: non-empty HTTP method consisting only of uppercase ASCII
  letters;
- `headers`: optional object mapping header names to arrays of strings.

Header names and values MUST satisfy HTTP Adapter validation rules.
Transport-controlled headers MUST be rejected, including `Host`,
`Content-Length`, `Transfer-Encoding`, `Connection`, `Keep-Alive`,
`Proxy-Connection`, `TE`, `Trailer`, and `Upgrade`.

Unknown target fields MUST be rejected.

The suite MUST NOT configure network mode, proxy policy, redirect policy,
or external-network authorization. These remain operator-controlled.

Target URLs MUST pass the runtime network policy checks before connection.
Suite validation MUST NOT contact target URLs.

## 5. HTTP Oracle

The root `oracle` object MUST contain:
- `type`: exactly `http`;
- `id`: non-empty Oracle identifier;
- `targets`: non-empty array of observation target objects;
- `connection_timeout_ns`: positive integer;
- `max_response_bytes`: positive integer;
- `max_concurrent_requests`: positive integer.

Each Oracle target MUST contain:
- `id`: non-empty identifier, unique within the Oracle target list;
- `url`: non-empty absolute HTTP or HTTPS URL;
- `headers`: optional object mapping header names to arrays of strings.

Oracle target IDs MUST NOT conflict with one another. Oracle URLs MUST
pass runtime network policy checks before connection. Suite validation
MUST NOT contact Oracle URLs.

Header names and values MUST satisfy HTTP Oracle validation rules.
Transport-controlled headers MUST be rejected, including `Host`,
`Content-Length`, `Transfer-Encoding`, `Connection`, `Keep-Alive`,
`Proxy-Connection`, `TE`, `Trailer`, and `Upgrade`.

The following ERK-controlled headers MUST also be rejected:
`X-ERK-Run-ID`, `X-ERK-Suite-ID`, and
`X-ERK-Observation-Phase`.

Unknown Oracle and Oracle target fields MUST be rejected.

The suite MUST NOT configure Oracle network mode, proxy policy,
redirect policy, or CLI Oracle execution.

## 6. Events

The root `events` field MUST be a non-empty array.

Each event object MUST contain:
- `id`: non-empty string, unique within the suite;
- `version`: positive unsigned 64-bit integer;
- `payload`: any valid JSON value.

The number of events MUST NOT exceed `limits.max_events`.
The serialized JSON representation of each payload MUST NOT exceed
`limits.max_payload_bytes`.

Numbers inside payloads MUST preserve their exact JSON representation.
Payloads MUST contain synthetic test data only.

Unknown event fields MUST be rejected.

## 7. Operator authority

The suite MUST NOT grant permissions or weaken operator policy.

Network access, CLI Oracle availability, executable paths, executable
allowlists, and external-target confirmation are exclusively
operator-controlled.

A suite MUST NOT:
- enable `external-public` network access;
- enable the CLI Oracle;
- define executable paths, commands, scripts, or arguments;
- expand an operator-configured executable allowlist;
- bypass external-target confirmation;
- weaken network restrictions or resource limits imposed by the operator.

An omitted operator permission MUST be treated as denied.

The `--allow-external` and `--confirm-external` flags remain exclusively
operator-controlled. A suite cannot replace either flag or its effect.

## 8. Limits and scenario constraints

The root `limits` object defines global execution and resource limits.

It MUST contain:
- `run_timeout_ns`;
- `connection_timeout_ns`;
- `request_timeout_ns`;
- `observation_timeout_ns`;
- `max_payload_bytes`;
- `max_response_bytes`;
- `max_observation_bytes`;
- `max_events`;
- `max_concurrent_requests`;
- `max_redirects`;
- `max_oracle_output_bytes`;
- `max_report_bytes`.

All limits MUST be positive integers and MUST fit their destination types.

Network policy, including network mode, redirect policy and proxy policy,
is exclusively operator-controlled and MUST NOT be configured by the suite.

Scenario-specific constraints are separate. They are derived from the
validated scenario definition and passed to the scenario planner as
`ScenarioConstraints`:
- `max_duration_ns`;
- `max_deliveries`.

Global limits MUST NOT be silently replaced by scenario constraints.
Scenario constraints MUST NOT weaken global limits.

## 9. Execution limits

The root `execution` object MUST contain:

- `max_scenarios`: positive unsigned 64-bit integer;
- `max_attempts`: positive unsigned 64-bit integer.

These values map to `EffectiveExecutionConfig`.

The number of scenarios in the suite MUST NOT exceed
`execution.max_scenarios`.

The total planned delivery attempts MUST NOT exceed
`execution.max_attempts`.

## 10. Versioning

The `version` field identifies the suite format version. It is independent
of the ERK binary version and report schema version.

Unsupported suite format versions MUST be rejected.

## 11. Scenarios

The root `scenarios` field MUST be a non-empty array.

Each scenario object MUST contain:

- `id`: non-empty string, unique within the suite;
- `type`: supported scenario type;
- `events`: non-empty array of event IDs referencing `events[].id`;
- `targets`: non-empty array of target IDs referencing `targets[].id`;
- `parameters`: JSON object containing scenario-specific parameters;
- `constraints`: object containing scenario-specific execution constraints.

Each scenario MUST reference existing event and target IDs.

Event IDs and target IDs MUST NOT be duplicated within a scenario.

The `constraints` object MUST contain:

- `max_duration_ns`: positive unsigned 64-bit integer;
- `max_deliveries`: positive unsigned 64-bit integer.

The supported scenario types and their requirements are:

### 11.1. duplicate

- Exactly one event.
- Exactly one target.
- `parameters` MUST contain `repetitions`.
- `repetitions` MUST be a positive unsigned integer.
- `repetitions` MUST NOT exceed `constraints.max_deliveries`.

No other parameters are permitted.

### 11.2. out-of-order

- At least two events.
- Exactly one target.
- The number of events MUST NOT exceed `constraints.max_deliveries`.
- `parameters` MUST contain `delivery_order`.
- `delivery_order` MUST be an array of event ID strings.
- Its length MUST equal the number of referenced events.
- Every referenced event ID MUST occur exactly once.
- The order MUST differ from the order in the scenario's `events` array.

No other parameters are permitted.

### 11.3. ambiguous-ack

- Exactly one event.
- Exactly one target.
- `constraints.max_deliveries` MUST be at least 2.
- `parameters` MUST be an empty object.

The planner MUST create exactly two delivery steps for the same event
and target. The delivery count is fixed by the scenario type.

### 11.4. concurrent

- At least two events.
- Exactly one target.
- The number of events MUST NOT exceed `constraints.max_deliveries`.
- `parameters` MUST contain `min_overlap_attempts` and
  `min_overlap_duration`.
- `min_overlap_attempts` MUST be an integer between 2 and the number
  of referenced events, inclusive.
- `min_overlap_duration` MUST be a positive Go duration string accepted
  by `time.ParseDuration`.
- The duration in nanoseconds MUST NOT exceed
  `constraints.max_duration_ns`.

Unknown scenario types and unknown scenario parameters MUST be rejected.

Scenario IDs MUST be unique within the suite.

## 12. Invariants

The root `invariants` field MUST be an array of invariant objects.

Each invariant object MUST contain:

- `id`: non-empty string, unique within the suite;
- `target`: target ID referencing `targets[].id`;
- `phase`: `INITIAL` or `FINAL`;
- `path`: a valid JSON Pointer;
- `operator`: one of the supported operators.

The `expected` field is conditional:

- For `eq`, `neq`, `gt`, `gte`, `lt`, and `lte`, `expected` MUST be
  present and MUST contain a valid JSON value.
- For `exists`, `expected` MUST be absent.

The `gt`, `gte`, `lt`, and `lte` operators MUST use a numeric
`expected` value.

The empty string is a valid JSON Pointer and refers to the root value.

A non-root JSON Pointer MUST begin with `/`.

JSON Pointer escape sequences MUST be valid. The only permitted
escape sequences are `~0` and `~1`.

Every invariant target MUST reference an existing target ID.

Unknown invariant fields MUST be rejected.

Duplicate invariant IDs MUST be rejected.
