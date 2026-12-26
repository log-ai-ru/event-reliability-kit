package config

import (
	"errors"
	"strings"

	"github.com/log-ai-ru/event-reliability-kit/internal/model"
)

func decodeOracle(value any) (SuiteOracle, error) {
	object, err := requireObject(value, "oracle")
	if err != nil {
		return SuiteOracle{}, err
	}
	if err := rejectUnknownFields(object, "oracle",
		"type", "id", "targets", "connection_timeout_ns",
		"max_response_bytes", "max_concurrent_requests"); err != nil {
		return SuiteOracle{}, err
	}
	if err := requireFields(object, "oracle",
		"type", "id", "targets", "connection_timeout_ns",
		"max_response_bytes", "max_concurrent_requests"); err != nil {
		return SuiteOracle{}, err
	}

	typeName, err := requireString(object["type"], "oracle.type")
	if err != nil {
		return SuiteOracle{}, err
	}
	if typeName != "http" {
		return SuiteOracle{}, invalid("oracle.type", errors.New("only HTTP Oracle is supported"))
	}

	idText, err := requireString(object["id"], "oracle.id")
	if err != nil {
		return SuiteOracle{}, err
	}
	if strings.TrimSpace(idText) == "" {
		return SuiteOracle{}, invalid("oracle.id", errors.New("must not be empty"))
	}

	targets, err := decodeOracleTargets(object["targets"])
	if err != nil {
		return SuiteOracle{}, err
	}

	connectionTimeout, err := requireUint64(object["connection_timeout_ns"], "oracle.connection_timeout_ns")
	if err != nil {
		return SuiteOracle{}, err
	}
	maxResponse, err := requireUint64(object["max_response_bytes"], "oracle.max_response_bytes")
	if err != nil {
		return SuiteOracle{}, err
	}
	maxConcurrent, err := requireUint64(object["max_concurrent_requests"], "oracle.max_concurrent_requests")
	if err != nil {
		return SuiteOracle{}, err
	}

	if err := validateDurationNS(connectionTimeout, "oracle.connection_timeout_ns"); err != nil {
		return SuiteOracle{}, err
	}
	if err := validateByteLimit(maxResponse, "oracle.max_response_bytes"); err != nil {
		return SuiteOracle{}, err
	}
	if err := validatePlatformInt(maxConcurrent, "oracle.max_concurrent_requests"); err != nil {
		return SuiteOracle{}, err
	}

	return SuiteOracle{
		Type:                  typeName,
		ID:                    model.OracleID(idText),
		Targets:               targets,
		ConnectionTimeoutNS:   connectionTimeout,
		MaxResponseBytes:      maxResponse,
		MaxConcurrentRequests: maxConcurrent,
	}, nil
}

func decodeOracleTargets(value any) ([]SuiteOracleTarget, error) {
	array, err := requireArray(value, "oracle.targets")
	if err != nil {
		return nil, err
	}
	if len(array) == 0 {
		return nil, invalid("oracle.targets", errors.New("at least one observation target is required"))
	}

	result := make([]SuiteOracleTarget, 0, len(array))
	seen := make(map[model.TargetID]struct{}, len(array))

	for i, raw := range array {
		path := indexedPath("oracle.targets", i)
		object, err := requireObject(raw, path)
		if err != nil {
			return nil, err
		}
		if err := rejectUnknownFields(object, path, "id", "url", "headers"); err != nil {
			return nil, err
		}
		if err := requireFields(object, path, "id", "url"); err != nil {
			return nil, err
		}

		idText, err := requireString(object["id"], path+".id")
		if err != nil {
			return nil, err
		}
		url, err := requireString(object["url"], path+".url")
		if err != nil {
			return nil, err
		}
		if strings.TrimSpace(idText) == "" || strings.TrimSpace(url) == "" {
			return nil, invalid(path, errors.New("target ID and URL must not be empty"))
		}

		if err := validateSuiteURL(url, path+".url"); err != nil {
			return nil, err
		}

		id := model.TargetID(idText)
		if _, exists := seen[id]; exists {
			return nil, invalid(path+".id", errors.New("duplicate observation target ID"))
		}
		seen[id] = struct{}{}

		headers := make(map[string][]string)
		if rawHeaders, exists := object["headers"]; exists {
			decoded, err := decodeHeaders(rawHeaders, path+".headers")
			if err != nil {
				return nil, err
			}
			if err := validateSuiteHeaders(decoded, path+".headers", true); err != nil {
				return nil, err
			}
			headers = headersToMap(decoded)
		}

		result = append(result, SuiteOracleTarget{
			ID:      id,
			URL:     url,
			Headers: headers,
		})
	}

	return result, nil
}

func decodeLimits(value any) (SuiteLimits, error) {
	object, err := requireObject(value, "limits")
	if err != nil {
		return SuiteLimits{}, err
	}

	fields := []string{
		"run_timeout_ns",
		"connection_timeout_ns",
		"request_timeout_ns",
		"observation_timeout_ns",
		"max_payload_bytes",
		"max_response_bytes",
		"max_observation_bytes",
		"max_events",
		"max_concurrent_requests",
		"max_redirects",
		"max_oracle_output_bytes",
		"max_report_bytes",
	}
	if err := rejectUnknownFields(object, "limits", fields...); err != nil {
		return SuiteLimits{}, err
	}
	if err := requireFields(object, "limits", fields...); err != nil {
		return SuiteLimits{}, err
	}

	values := make([]uint64, len(fields))
	for i, field := range fields {
		values[i], err = requireUint64(object[field], "limits."+field)
		if err != nil {
			return SuiteLimits{}, err
		}
	}

	for _, i := range []int{0, 1, 2, 3} {
		if err := validateDurationNS(values[i], "limits."+fields[i]); err != nil {
			return SuiteLimits{}, err
		}
	}

	for _, i := range []int{4, 5, 6, 10, 11} {
		if err := validateByteLimit(values[i], "limits."+fields[i]); err != nil {
			return SuiteLimits{}, err
		}
	}

	if err := validatePlatformInt(values[8], "limits.max_concurrent_requests"); err != nil {
		return SuiteLimits{}, err
	}

	return SuiteLimits{
		RunTimeoutNS:          values[0],
		ConnectionTimeoutNS:   values[1],
		RequestTimeoutNS:      values[2],
		ObservationTimeoutNS:  values[3],
		MaxPayloadBytes:       values[4],
		MaxResponseBytes:      values[5],
		MaxObservationBytes:   values[6],
		MaxEvents:             values[7],
		MaxConcurrentRequests: values[8],
		MaxRedirects:          values[9],
		MaxOracleOutputBytes:  values[10],
		MaxReportBytes:        values[11],
	}, nil
}

func decodeExecution(value any) (SuiteExecution, error) {
	object, err := requireObject(value, "execution")
	if err != nil {
		return SuiteExecution{}, err
	}
	if err := rejectUnknownFields(object, "execution", "max_scenarios", "max_attempts"); err != nil {
		return SuiteExecution{}, err
	}
	if err := requireFields(object, "execution", "max_scenarios", "max_attempts"); err != nil {
		return SuiteExecution{}, err
	}

	maxScenarios, err := requireUint64(object["max_scenarios"], "execution.max_scenarios")
	if err != nil {
		return SuiteExecution{}, err
	}
	maxAttempts, err := requireUint64(object["max_attempts"], "execution.max_attempts")
	if err != nil {
		return SuiteExecution{}, err
	}

	return SuiteExecution{
		MaxScenarios: maxScenarios,
		MaxAttempts:  maxAttempts,
	}, nil
}
