package model

import (
	"errors"
	"net/http"
	"strings"
	"time"
)

type TransportOutcome string

const (
	TransportNotSent          TransportOutcome = "NOT_SENT"
	TransportResponseReceived TransportOutcome = "HTTP_RESPONSE_RECEIVED"
	TransportOutcomeUnknown   TransportOutcome = "OUTCOME_UNKNOWN"
)

type ErrorCategory string

const (
	ErrorConfigInvalid      ErrorCategory = "CONFIG_INVALID"
	ErrorPolicyDenied       ErrorCategory = "POLICY_DENIED"
	ErrorTransport          ErrorCategory = "TRANSPORT_ERROR"
	ErrorOracleUnavailable  ErrorCategory = "ORACLE_UNAVAILABLE"
	ErrorObservationInvalid ErrorCategory = "OBSERVATION_INVALID"
	ErrorScenario           ErrorCategory = "SCENARIO_ERROR"
	ErrorEvaluation         ErrorCategory = "EVALUATION_ERROR"
	ErrorReportEncoding     ErrorCategory = "REPORT_ENCODING_ERROR"
	ErrorArtifactOutput     ErrorCategory = "ARTIFACT_OUTPUT_ERROR"
	ErrorCancelled          ErrorCategory = "CANCELLED"
)

func (c ErrorCategory) IsValid() bool {
	switch c {
	case ErrorConfigInvalid,
		ErrorPolicyDenied,
		ErrorTransport,
		ErrorOracleUnavailable,
		ErrorObservationInvalid,
		ErrorScenario,
		ErrorEvaluation,
		ErrorReportEncoding,
		ErrorArtifactOutput,
		ErrorCancelled:
		return true
	default:
		return false
	}
}

type HeaderValue struct {
	name  string
	value string
}

func NewHeaderValue(name, value string) (HeaderValue, error) {
	name = strings.TrimSpace(name)
	if name == "" || len(name) > 128 {
		return HeaderValue{}, errors.New("invalid response header name")
	}
	for _, r := range name {
		if !isHTTPTokenChar(r) {
			return HeaderValue{}, errors.New("invalid response header name")
		}
	}
	if len(value) > 1024 {
		return HeaderValue{}, errors.New("response header value exceeds limit")
	}
	for _, r := range value {
		if r == '\r' || r == '\n' || r == 0 {
			return HeaderValue{}, errors.New("invalid response header value")
		}
	}
	return HeaderValue{name: strings.ToLower(name), value: value}, nil
}

func isHTTPTokenChar(r rune) bool {
	if r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' ||
		r >= '0' && r <= '9' {
		return true
	}
	return strings.ContainsRune("!#$%&'*+-.^_`|~", r)
}

func (h HeaderValue) Name() string {
	return h.name
}

func (h HeaderValue) Value() string {
	return h.value
}

type ResponseMetadata struct {
	headers       []HeaderValue
	bytesReceived uint64
	bodyDigest    string
}

func NewResponseMetadata(
	headers []HeaderValue,
	bytesReceived uint64,
	bodyDigest string,
) (ResponseMetadata, error) {
	if len(headers) > 32 {
		return ResponseMetadata{}, errors.New("too many response headers")
	}
	if len(bodyDigest) > 128 {
		return ResponseMetadata{}, errors.New("response body digest exceeds limit")
	}

	allowed := map[string]bool{
		"content-type":   true,
		"content-length": true,
		"retry-after":    true,
		"date":           true,
	}

	copied := make([]HeaderValue, len(headers))
	seen := make(map[string]bool, len(headers))

	for i, header := range headers {
		if header.name == "" || len(header.name) > 128 ||
			len(header.value) > 1024 {
			return ResponseMetadata{}, errors.New("invalid response metadata header")
		}
		if !allowed[header.name] {
			return ResponseMetadata{}, errors.New("response header is not allowlisted")
		}
		if seen[header.name] {
			return ResponseMetadata{}, errors.New("duplicate response metadata header")
		}
		seen[header.name] = true
		copied[i] = HeaderValue{name: header.name, value: header.value}
	}

	return ResponseMetadata{
		headers:       copied,
		bytesReceived: bytesReceived,
		bodyDigest:    bodyDigest,
	}, nil
}

func (m ResponseMetadata) Headers() []HeaderValue {
	result := make([]HeaderValue, len(m.headers))
	copy(result, m.headers)
	return result
}

func (m ResponseMetadata) BytesReceived() uint64 {
	return m.bytesReceived
}

func (m ResponseMetadata) BodyDigest() string {
	return m.bodyDigest
}

type DeliveryResult struct {
	outcome          TransportOutcome
	startedAt        *time.Time
	completedAt      *time.Time
	httpStatus       *int
	responseMetadata ResponseMetadata
	errorCategory    ErrorCategory
}

func NewDeliveryResult(
	outcome TransportOutcome,
	startedAt *time.Time,
	completedAt *time.Time,
	httpStatus *int,
	metadata ResponseMetadata,
	errorCategory ErrorCategory,
) (DeliveryResult, error) {
	switch outcome {
	case TransportNotSent, TransportResponseReceived, TransportOutcomeUnknown:
	default:
		return DeliveryResult{}, errors.New("invalid transport outcome")
	}

	if errorCategory != "" && !errorCategory.IsValid() {
		return DeliveryResult{}, errors.New("invalid error category")
	}

	if httpStatus != nil {
		if *httpStatus < 100 || *httpStatus > 599 {
			return DeliveryResult{}, errors.New("invalid HTTP status")
		}
		if outcome != TransportResponseReceived {
			return DeliveryResult{}, errors.New("HTTP status requires a received response")
		}
	}

	if outcome == TransportResponseReceived && httpStatus == nil {
		return DeliveryResult{}, errors.New("received response requires HTTP status")
	}

	if outcome == TransportNotSent && httpStatus != nil {
		return DeliveryResult{}, errors.New("NOT_SENT cannot include HTTP status")
	}

	if outcome == TransportOutcomeUnknown && httpStatus != nil {
		return DeliveryResult{}, errors.New("unknown outcome cannot include HTTP status")
	}

	if startedAt != nil && completedAt != nil && completedAt.Before(*startedAt) {
		return DeliveryResult{}, errors.New("completion precedes start")
	}

	if completedAt != nil && startedAt == nil {
		return DeliveryResult{}, errors.New("completion time requires start time")
	}

	if outcome == TransportNotSent && metadata.bytesReceived != 0 {
		return DeliveryResult{}, errors.New("NOT_SENT cannot include received response bytes")
	}

	if outcome != TransportResponseReceived &&
		(len(metadata.headers) != 0 || metadata.bodyDigest != "") {
		return DeliveryResult{}, errors.New("response metadata requires a received response")
	}

	result := DeliveryResult{
		outcome:          outcome,
		responseMetadata: cloneResponseMetadata(metadata),
		errorCategory:    errorCategory,
	}

	if startedAt != nil {
		value := *startedAt
		result.startedAt = &value
	}
	if completedAt != nil {
		value := *completedAt
		result.completedAt = &value
	}
	if httpStatus != nil {
		value := *httpStatus
		result.httpStatus = &value
	}

	return result, nil
}

func cloneResponseMetadata(metadata ResponseMetadata) ResponseMetadata {
	headers := make([]HeaderValue, len(metadata.headers))
	copy(headers, metadata.headers)
	return ResponseMetadata{
		headers:       headers,
		bytesReceived: metadata.bytesReceived,
		bodyDigest:    metadata.bodyDigest,
	}
}

func (r DeliveryResult) Outcome() TransportOutcome {
	return r.outcome
}

func (r DeliveryResult) StartedAt() (time.Time, bool) {
	if r.startedAt == nil {
		return time.Time{}, false
	}
	return *r.startedAt, true
}

func (r DeliveryResult) CompletedAt() (time.Time, bool) {
	if r.completedAt == nil {
		return time.Time{}, false
	}
	return *r.completedAt, true
}

func (r DeliveryResult) HTTPStatus() (int, bool) {
	if r.httpStatus == nil {
		return 0, false
	}
	return *r.httpStatus, true
}

func (r DeliveryResult) ResponseMetadata() ResponseMetadata {
	return cloneResponseMetadata(r.responseMetadata)
}

func (r DeliveryResult) ErrorCategory() (ErrorCategory, bool) {
	if r.errorCategory == "" {
		return "", false
	}
	return r.errorCategory, true
}

var _ = http.StatusOK
