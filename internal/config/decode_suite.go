package config

import (
	"errors"
	"fmt"

	"github.com/log-ai-ru/event-reliability-kit/internal/model"
)

func LoadSuiteFile(path string, options LoadOptions) (Suite, error) {
	value, err := LoadFile(path, options)
	if err != nil {
		return Suite{}, err
	}
	return decodeSuite(value)
}

func decodeSuite(value any) (Suite, error) {
	root, err := requireObject(value, "suite")
	if err != nil {
		return Suite{}, err
	}

	fields := []string{
		"version",
		"metadata",
		"targets",
		"oracle",
		"limits",
		"execution",
		"events",
		"scenarios",
		"invariants",
	}
	if err := rejectUnknownFields(root, "suite", fields...); err != nil {
		return Suite{}, err
	}
	if err := requireFields(root, "suite", fields...); err != nil {
		return Suite{}, err
	}

	version, err := requireString(root["version"], "version")
	if err != nil {
		return Suite{}, err
	}
	if version != SuiteFormatVersion {
		return Suite{}, fmt.Errorf(
			"%w: got %q, supported version is %q",
			ErrUnsupportedVersion,
			version,
			SuiteFormatVersion,
		)
	}

	metadata, err := decodeMetadata(root["metadata"])
	if err != nil {
		return Suite{}, err
	}

	targets, err := decodeTargets(root["targets"])
	if err != nil {
		return Suite{}, err
	}

	oracle, err := decodeOracle(root["oracle"])
	if err != nil {
		return Suite{}, err
	}

	limits, err := decodeLimits(root["limits"])
	if err != nil {
		return Suite{}, err
	}

	execution, err := decodeExecution(root["execution"])
	if err != nil {
		return Suite{}, err
	}

	events, err := decodeEvents(root["events"], limits)
	if err != nil {
		return Suite{}, err
	}

	scenarios, err := decodeScenarios(
		root["scenarios"],
		events,
		targets,
		execution,
	)
	if err != nil {
		return Suite{}, err
	}

	invariants, err := decodeInvariants(root["invariants"], targets)
	if err != nil {
		return Suite{}, err
	}

	if err := validateSuiteReferences(targets, oracle, scenarios, invariants); err != nil {
		return Suite{}, err
	}

	return Suite{
		Version:    version,
		Metadata:   metadata,
		Targets:    targets,
		Oracle:     oracle,
		Limits:     limits,
		Execution:  execution,
		Events:     events,
		Scenarios:  scenarios,
		Invariants: invariants,
	}, nil
}

func validateSuiteReferences(
	targets []SuiteTarget,
	oracle SuiteOracle,
	scenarios []SuiteScenario,
	invariants []SuiteInvariant,
) error {
	targetIDs := make(map[model.TargetID]struct{}, len(targets))
	for _, target := range targets {
		targetIDs[target.ID] = struct{}{}
	}

	oracleTargetIDs := make(map[model.TargetID]struct{}, len(oracle.Targets))
	for _, target := range oracle.Targets {
		oracleTargetIDs[target.ID] = struct{}{}
	}

	for i, scenario := range scenarios {
		for _, targetID := range scenario.Targets {
			if _, exists := targetIDs[targetID]; !exists {
				return invalid(
					fmt.Sprintf("scenarios[%d].targets", i),
					errors.New("scenario references an unknown SUT target"),
				)
			}
		}
	}

	for i, invariant := range invariants {
		if _, exists := targetIDs[invariant.Target]; !exists {
			return invalid(
				fmt.Sprintf("invariants[%d].target", i),
				errors.New("invariant references an unknown SUT target"),
			)
		}
		if _, exists := oracleTargetIDs[invariant.Target]; !exists {
			return invalid(
				fmt.Sprintf("invariants[%d].target", i),
				errors.New("invariant target has no corresponding Oracle observation target"),
			)
		}
	}

	return nil
}
