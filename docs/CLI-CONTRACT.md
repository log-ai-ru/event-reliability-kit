# ERK CLI Contract

Version: 1.0.0-draft

## 1. General

The command-line application is named `erk`.

The CLI is the public interface and composition root. It loads and validates
untrusted suite files, applies operator-controlled permissions and limits,
constructs execution components, invokes the Runner, encodes reports, and
publishes artifacts.

Suite configuration MUST NOT grant permissions or weaken operator policy.

## 2. Commands

### 2.1 validate

    erk validate --suite PATH

Parses and validates the suite without contacting targets or Oracles and
without executing local processes.

Successful validation prints a concise confirmation and exits with code 0.

### 2.2 run

    erk run --suite PATH [--output-dir PATH] [--format FORMAT]
            [--seed UINT64] [--allow-external] [--confirm-external]

Runs a validated suite.

The effective network policy defaults to local-only.
Output directory, report format, and seed defaults are specified in
Section 8, resolved by the CLI before execution, and recorded in run evidence.

Supported report formats:
- json
- markdown
- json,markdown

The effective seed, limits, and network policy MUST be recorded in run evidence.

`--allow-external` enables the external-public network policy. It does not
authorize testing a target and does not permit private, loopback, link-local,
reserved, documentation, benchmarking, multicast, unspecified, shared-address,
or metadata-service destinations.

When an effective target or HTTP Oracle destination is outside loopback,
the CLI MUST display the external-target warning and require
`--confirm-external`. The confirmation flag MUST NOT suppress the warning.

If external access is requested without explicit confirmation, execution
MUST NOT begin.

The warning MUST explain possible real business side effects, downstream
workflows, notifications, service charges, and irreversible operations.
The operator confirms authorization and suitability of the target.

### 2.3 list

    erk list

Lists supported scenario identifiers and concise descriptions.

### 2.4 describe

    erk describe SCENARIO

Displays the supported semantics, parameters, constraints, and limitations
of the named scenario. It MUST NOT expose hidden implementation details.

Unknown scenario identifiers are CLI usage errors.

### 2.5 version

    erk version

Displays the ERK binary version.

## 3. Suite validation

Suite files are untrusted input.

Validation MUST:
- reject unknown fields;
- reject missing required fields and invalid values;
- reject unsupported operators and duplicate invariant IDs;
- validate scenario-specific parameters;
- parse numeric values without lossy coercion;
- distinguish missing paths from explicit JSON null;
- reject duplicate JSON object member names at every nesting level;
- enforce safe defaults and maximum resource limits;
- reject executable paths, shell commands, and scripts supplied by a suite.

Validation MUST complete before network access or process execution.

Secrets MUST NOT be stored in committed suite files or included in reports.

## 4. Exit codes

| Code | Meaning |
|---:|---|
| 0 | Experiment passed; requested artifacts published or not requested |
| 1 | Experiment completed with invariant or scenario failure |
| 2 | Execution error; no reliable experiment conclusion |
| 3 | Invalid suite |
| 4 | CLI usage error |
| 5 | Report encoding or artifact publication error |

Exit-code mapping:

1. CLI usage error: 4.
2. Invalid suite: 3.
3. Finalized experiment status `ERROR`: 2.
4. Finalized experiment status `FAIL`: 1.
5. Finalized experiment status `PASS` with artifact status `PARTIAL`
   or `FAILED`: 5.
6. Finalized experiment status `PASS` with artifact status `WRITTEN`
   or `NOT_REQUESTED`: 0.

The CLI MUST map the finalized experiment status produced by the Runner.
It MUST NOT independently recalculate experiment status.

Artifact publication errors MUST NOT change the finalized experiment
status. A proven experiment failure retains exit code 1 even if artifact
publication subsequently fails. An experiment with status `ERROR`
retains exit code 2 even if artifact publication also fails.

The CLI MUST print both experiment status and artifact status when both
are available. Artifact failures MUST NOT modify finalized experiment status.


Artifact status values:

- `WRITTEN`: every requested artifact was published successfully.
- `PARTIAL`: at least one requested artifact was published and at least one was not.
- `FAILED`: no requested artifact was published successfully.
- `NOT_REQUESTED`: no report output was requested.

The CLI MUST identify the publication result of each requested artifact.
A partial publication MUST NOT cause successful artifacts to be overwritten
or removed automatically.

## 5. Output behavior

Human-readable status and diagnostics are written to stderr.
The CLI composition root publishes requested report artifacts. The report
package only constructs JSON and Markdown representations.

The CLI MUST NOT overwrite existing artifacts.

Partial publication MUST be reported explicitly, including the status of
each requested artifact.

Diagnostics MUST NOT include credentials, secret values, or unredacted
response bodies.

## 6. Operator permissions

Network permissions are operator-controlled CLI inputs.

The default policy is local-only. External-public access requires
`--allow-external` and explicit acknowledgement with `--confirm-external`.

A suite MUST NOT enable external access or change the effective network policy.

CLI Oracle and local process execution are deferred and are not part of the
MVP or v1.0.0. A suite MUST NOT enable future process execution, supply
executable paths, or widen operator-controlled permissions.

## 7. Compatibility and versioning

Suite version, ERK binary version, and report schema version are independent.

Changes to command syntax, exit codes, or output behavior require an update
to this contract and corresponding CLI tests.

## Default values and precedence

The following defaults are normative for CLI contract v1.0.0:

| Setting | Default | Override |
|---|---|---|
| Seed | Cryptographically random `uint64` | `--seed UINT64` |
| Output directory | `./erk-results` | `--output-dir PATH` |
| Report format | `json,markdown` | `--format FORMAT` |
| Network policy | `local-only` | `--allow-external` enables `external-public` |

When `--seed` is omitted, the CLI MUST generate the seed using a cryptographically
secure random source. Failure to obtain a seed MUST prevent execution. The
effective seed MUST be recorded in evidence so the run can be reproduced.

When `--output-dir` or `--format` is omitted, the CLI MUST use the defaults above.
The CLI MUST resolve these values into the effective execution configuration
before starting the run.

Network policy is controlled exclusively by CLI operator flags and MUST NOT be
widened by suite contents. `--allow-external` enables `external-public` mode but
does not bypass the separate `--confirm-external` requirement for non-loopback
targets or HTTP Oracle endpoints. The external-target warning MUST still be
displayed when confirmation is supplied.
