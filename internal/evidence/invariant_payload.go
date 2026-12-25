package evidence

import (
	"errors"
	"strings"
	"unicode/utf8"

	"github.com/log-ai-ru/event-reliability-kit/internal/model"
)

type InvariantEvaluatedPayload struct {
	invariantID   model.InvariantID
	path          string
	operator      model.InvariantOperator
	result        model.InvariantStatus
	actual        *model.JSONValue
	expected      *model.JSONValue
	diagnostic    string
	errorCategory *model.ErrorCategory
}

func NewInvariantEvaluatedPayload(
	invariantID model.InvariantID,
	path string,
	operator model.InvariantOperator,
	result model.InvariantStatus,
	actual *model.JSONValue,
	expected *model.JSONValue,
	diagnostic string,
	errorCategory *model.ErrorCategory,
) (InvariantEvaluatedPayload, error) {
	if invariantID == "" {
		return InvariantEvaluatedPayload{}, errors.New("invariant ID is required")
	}
	if !validInvariantOperator(operator) {
		return InvariantEvaluatedPayload{}, errors.New("invalid invariant operator")
	}
	if !validJSONPointer(path) {
		return InvariantEvaluatedPayload{}, errors.New("invalid JSON Pointer")
	}
	if !validInvariantStatus(result) {
		return InvariantEvaluatedPayload{}, errors.New("invalid invariant result")
	}
	if len(diagnostic) > 1024 {
		return InvariantEvaluatedPayload{}, errors.New("invariant diagnostic exceeds maximum length")
	}

	if actual != nil && !actual.IsValid() {
		return InvariantEvaluatedPayload{}, errors.New("actual value must be valid JSON")
	}
	if expected != nil && !expected.IsValid() {
		return InvariantEvaluatedPayload{}, errors.New("expected value must be valid JSON")
	}

	if operator == model.OperatorExists {
		if expected != nil {
			return InvariantEvaluatedPayload{}, errors.New("exists operator must not contain expected value")
		}
	} else if expected == nil {
		return InvariantEvaluatedPayload{}, errors.New("comparison operator requires expected value")
	}

	if result == model.InvariantError {
		if errorCategory == nil || !errorCategory.IsValid() {
			return InvariantEvaluatedPayload{}, errors.New("error result requires a valid error category")
		}
	} else if errorCategory != nil {
		return InvariantEvaluatedPayload{}, errors.New("non-error result must not contain error category")
	}

	payload := InvariantEvaluatedPayload{
		invariantID: invariantID,
		path:        path,
		operator:    operator,
		result:      result,
		diagnostic:  diagnostic,
	}

	if actual != nil {
		value := *actual
		payload.actual = &value
	}
	if expected != nil {
		value := *expected
		payload.expected = &value
	}
	payload.errorCategory = cloneErrorCategory(errorCategory)

	return payload, nil
}

func validJSONPointer(path string) bool {
	if !utf8.ValidString(path) {
		return false
	}
	if path == "" {
		return true
	}
	if !strings.HasPrefix(path, "/") {
		return false
	}

	for i := 0; i < len(path); i++ {
		if path[i] != '~' {
			continue
		}
		if i+1 >= len(path) || (path[i+1] != '0' && path[i+1] != '1') {
			return false
		}
		i++
	}
	return true
}

func validInvariantOperator(operator model.InvariantOperator) bool {
	switch operator {
	case model.OperatorEQ,
		model.OperatorNEQ,
		model.OperatorGT,
		model.OperatorGTE,
		model.OperatorLT,
		model.OperatorLTE,
		model.OperatorExists:
		return true
	default:
		return false
	}
}

func validInvariantStatus(status model.InvariantStatus) bool {
	switch status {
	case model.InvariantPassed,
		model.InvariantFailed,
		model.InvariantError:
		return true
	default:
		return false
	}
}

func (p InvariantEvaluatedPayload) InvariantID() model.InvariantID {
	return p.invariantID
}

func (p InvariantEvaluatedPayload) Path() string {
	return p.path
}

func (p InvariantEvaluatedPayload) Operator() model.InvariantOperator {
	return p.operator
}

func (p InvariantEvaluatedPayload) Result() model.InvariantStatus {
	return p.result
}

func (p InvariantEvaluatedPayload) Actual() (model.JSONValue, bool) {
	if p.actual == nil {
		return model.JSONValue{}, false
	}
	return *p.actual, true
}

func (p InvariantEvaluatedPayload) Expected() (model.JSONValue, bool) {
	if p.expected == nil {
		return model.JSONValue{}, false
	}
	return *p.expected, true
}

func (p InvariantEvaluatedPayload) Diagnostic() string {
	return p.diagnostic
}

func (p InvariantEvaluatedPayload) ErrorCategory() (model.ErrorCategory, bool) {
	if p.errorCategory == nil {
		return "", false
	}
	return *p.errorCategory, true
}

func (InvariantEvaluatedPayload) eventType() EventType {
	return EventInvariantEvaluated
}
