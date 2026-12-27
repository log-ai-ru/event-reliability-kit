package main

import (
	"context"
	"crypto/rand"
	"encoding/binary"
	"fmt"
	"math"
	"os"
	"time"

	"github.com/log-ai-ru/event-reliability-kit/internal/config"
	"github.com/log-ai-ru/event-reliability-kit/internal/evaluator"
	"github.com/log-ai-ru/event-reliability-kit/internal/evidence"
	"github.com/log-ai-ru/event-reliability-kit/internal/model"
	"github.com/log-ai-ru/event-reliability-kit/internal/netpolicy"
	"github.com/log-ai-ru/event-reliability-kit/internal/report"
	"github.com/log-ai-ru/event-reliability-kit/internal/runner"
	"github.com/log-ai-ru/event-reliability-kit/internal/version"
)

func runCommand(args []string) int {
	flags, err := parseRunFlags(args)
	if err != nil {
		fmt.Fprintf(os.Stderr, "usage error: %v\n", err)
		return 4
	}

	suite, digest, err := config.LoadSuiteFileWithDigest(
		flags.suitePath,
		config.LoadOptions{},
	)
	if err != nil {
		fmt.Fprintf(os.Stderr, "invalid suite: %v\n", err)
		return 3
	}

	seed := flags.seed
	if !flags.seedSet {
		var raw [8]byte
		if _, err := rand.Read(raw[:]); err != nil {
			fmt.Fprintf(os.Stderr, "cannot generate seed: %v\n", err)
			return 2
		}
		seed = binary.BigEndian.Uint64(raw[:])
	}

	var runIDBytes [16]byte
	if _, err := rand.Read(runIDBytes[:]); err != nil {
		fmt.Fprintf(os.Stderr, "cannot generate run ID: %v\n", err)
		return 2
	}
	runID := fmt.Sprintf("%x", runIDBytes[:])

	effective, err := buildEffectiveRunConfig(suite, flags.allowExternal)
	if err != nil {
		fmt.Fprintf(os.Stderr, "invalid effective configuration: %v\n", err)
		return 3
	}

	jobs, err := buildScenarioJobs(suite)
	if err != nil {
		fmt.Fprintf(os.Stderr, "cannot build scenarios: %v\n", err)
		return 3
	}

	invariants, err := buildInvariantDefinitions(suite)
	if err != nil {
		fmt.Fprintf(os.Stderr, "cannot build invariants: %v\n", err)
		return 3
	}

	mode := netpolicy.NetworkModeLocalOnly
	if flags.allowExternal {
		mode = netpolicy.NetworkModeExternalPublic
	}

	if suite.Limits.RunTimeoutNS > math.MaxInt64 {
		fmt.Fprintln(os.Stderr, "run timeout exceeds supported duration")
		return 3
	}

	ctx, cancel := context.WithTimeout(
		context.Background(),
		time.Duration(suite.Limits.RunTimeoutNS),
	)
	defer cancel()

	if err := checkRunNetwork(ctx, suite, flags.allowExternal, flags.confirmExternal); err != nil {
		fmt.Fprintf(os.Stderr, "network policy: %v\n", err)
		return 4
	}

	adapter, err := buildHTTPAdapter(suite, mode)
	if err != nil {
		fmt.Fprintf(os.Stderr, "cannot create HTTP adapter: %v\n", err)
		return 2
	}
	defer adapter.Close()

	oracle, err := buildHTTPOracle(suite, mode)
	if err != nil {
		fmt.Fprintf(os.Stderr, "cannot create HTTP Oracle: %v\n", err)
		return 2
	}
	defer oracle.Close()

	targetIDs := make([]model.TargetID, 0, len(suite.Oracle.Targets))
	for _, target := range suite.Oracle.Targets {
		targetIDs = append(targetIDs, target.ID)
	}

	collector, err := evidence.NewCollector(time.Now(), time.Now)
	if err != nil {
		fmt.Fprintf(os.Stderr, "cannot create evidence collector: %v\n", err)
		return 2
	}

	executor, err := runner.New(
		adapter,
		oracle,
		evaluator.DefaultEvaluator{},
		collector,
	)
	if err != nil {
		fmt.Fprintf(os.Stderr, "cannot create runner: %v\n", err)
		return 2
	}

	result, snapshot, err := executor.Run(ctx, runner.RunRequest{
		RunID:           model.RunID(runID),
		SuiteID:         suite.Metadata.ID,
		SuiteVersion:    suite.Version,
		SuiteDigest:     digest,
		BinaryVersion:   version.Binary,
		Seed:            seed,
		EffectiveConfig: effective,
		Scenarios:       jobs,
		TargetIDs:       targetIDs,
		Invariants:      invariants,
	})
	if err != nil {
		fmt.Fprintf(os.Stderr, "execution error: %v\n", err)
		return 2
	}

	status := fmt.Sprint(result.Status())
	fmt.Fprintf(os.Stderr, "run %s: %s\n", runID, status)

	artifactResult := artifactsFailed
	document, reportErr := report.NewDocument(result, snapshot)
	if reportErr != nil {
		fmt.Fprintf(os.Stderr, "cannot build report: %v\n", reportErr)
	} else {
		artifactResult = publishRunReports(
			document,
			flags.outputDir,
			flags.format,
			suite.Limits.MaxReportBytes,
		)
	}

	fmt.Fprintf(os.Stderr, "artifacts: %s\n", artifactResult)
	switch status {
	case "PASS":
		if artifactResult != artifactsWritten {
			return 5
		}
		return 0
	case "FAIL":
		return 1
	case "ERROR":
		return 2
	default:
		fmt.Fprintf(os.Stderr, "unknown execution status: %s\n", status)
		return 2
	}
}
