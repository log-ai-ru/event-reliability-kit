[English](README.md) | [Русский](README.ru.md)

[![CI passing](https://github.com/log-ai-ru/event-reliability-kit/actions/workflows/ci.yml/badge.svg)](https://github.com/log-ai-ru/event-reliability-kit/actions/workflows/ci.yml)
# Event Reliability Kit (ERK)

**Event Reliability Kit (ERK)** is an open-source command-line tool for
testing how HTTP-based systems handle unreliable event delivery.

ERK runs controlled experiments with synthetic events and evaluates
declarative invariants against state observations returned by the target
system.

The project is written in Go and uses only the Go standard library.

## Status

ERK is an open-source project. The repository contains the MVP
implementation and automated tests. Latest stable release: <img src="https://img.shields.io/github/v/release/log-ai-ru/event-reliability-kit" alt="Latest Release">.

## Features

- Synthetic declarative event definitions with stable event identity.
- Configurable HTTP event delivery.
- Four reliability scenarios:
  - `duplicate` — repeated delivery of the same logical event;
  - `out-of-order` — delivery in an order different from logical order;
  - `ambiguous-ack` — acknowledgement loss and uncertain delivery outcome;
  - `concurrent` — overlapping delivery attempts.
- HTTP state Oracle.
- Declarative invariants with `eq`, `neq`, `gt`, `gte`, `lt`, `lte`,
  and `exists` operators.
- Append-only execution evidence.
- JSON and Markdown reports.
- Local-target-first network policy and explicit external-target
  acknowledgement.
- No third-party Go dependencies.

## Requirements

- Go 1.27 or later.

**macOS ARM64 validation:** Native tests, the race detector, `go vet`, and the CLI build passed locally on Apple Silicon with Go 1.27.5. GitHub-hosted macOS ARM64 CI remains unverified because GitHub reported hosted-runner capacity constraints and the affected job did not reach test execution. The macOS ARM64 target remains enabled in CI.


## Build

    go build ./cmd/erk

Or install the command from the repository:

    go install github.com/log-ai-ru/event-reliability-kit/cmd/erk@latest

## CLI

Show the available commands:

    erk

Show the binary version:

    erk version

List supported scenarios:

    erk list

Describe a scenario:

    erk describe duplicate

Validate a suite:

    erk validate --suite suite.json

Run an experiment:

    erk run --suite suite.json

The default report directory is `./erk-results`. The default report formats
are JSON and Markdown.

Use `erk run --help` to inspect available run options.

## Security model

ERK treats suite files as untrusted declarative input.

- Local targets are allowed by default.
- Public external targets require both `--allow-external` and
  `--confirm-external`.
- Private, reserved, and otherwise prohibited destinations remain blocked.
- DNS results are validated and selected addresses are pinned for
  connections.
- Actual remote peer addresses are checked.
- HTTP redirects and proxy environment settings are not followed.
- Request, observation, response-size, and execution limits are enforced.
- Oracle state is redacted before evidence persistence.

Only run experiments against systems you own or are explicitly authorized
to test. Even bounded test traffic can affect target availability or state.

## Demonstration

The repository includes a self-contained demonstration:

    go run ./examples/vulnerable-vs-safe

The runnable demonstration focuses on ambiguous acknowledgements. It compares
vulnerable and safe retry handling using synthetic data. The automated tests
also cover duplicate delivery, out-of-order processing, and concurrent requests.

Automated test observations:

| Scenario | Vulnerable handler | Safe handler |
|---|---|---|
| `duplicate` / retry | 2 operations processed | 1 operation processed |
| `out-of-order` | Applied versions: `[2, 1]` | Applied versions: `[1, 2]` |
| `ambiguous-ack` / retry | 2 operations processed | 1 operation processed |
| `concurrent` | Overlap of at least 2 requests verified in the vulnerable handler test | Safe handler comparison not covered |


The demonstration uses synthetic data and does not require Docker or
external infrastructure.

## Documentation

- [Specification](SPECIFICATION.md)
- [Architecture](ARCHITECTURE.md)
- [CLI contract](docs/CLI-CONTRACT.md)
- [Suite format](docs/SUITE-FORMAT.md)
- [Model contracts](docs/design/MODEL-CONTRACTS.md)
- [Threat model](docs/THREAT-MODEL.md)
- [Design decisions](docs/DESIGN-DECISIONS.md)
- [Test scenarios](docs/TEST-SCENARIOS.md)
- [Limitations](docs/LIMITATIONS.md)

## Testing

Run all tests:

    go test ./...

Run the race detector:

    go test -race ./...

Run static analysis:

    go vet ./...

## Scope boundaries

The MVP does not include:

- CLI Oracle or local process execution;
- SQL Oracle;
- message brokers or queues;
- webhook relay functionality;
- production event capture or replay.

ERK is an independent, self-contained reliability-testing tool.

## License

MIT. See [LICENSE](LICENSE).
