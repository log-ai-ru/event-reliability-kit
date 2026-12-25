package model

import (
	"errors"
	"unicode/utf8"
)

type InvariantID string

type InvariantOperator string

const (
	OperatorEQ     InvariantOperator = "eq"
	OperatorNEQ    InvariantOperator = "neq"
	OperatorGT     InvariantOperator = "gt"
	OperatorGTE    InvariantOperator = "gte"
	OperatorLT     InvariantOperator = "lt"
	OperatorLTE    InvariantOperator = "lte"
	OperatorExists InvariantOperator = "exists"
)

func (o InvariantOperator) IsValid() bool {
	switch o {
	case OperatorEQ, OperatorNEQ, OperatorGT, OperatorGTE,
		OperatorLT, OperatorLTE, OperatorExists:
		return true
	default:
		return false
	}
}

func isNumericOperator(operator InvariantOperator) bool {
	switch operator {
	case OperatorGT, OperatorGTE, OperatorLT, OperatorLTE:
		return true
	default:
		return false
	}
}

func validateJSONPointer(path string) error {
	if !utf8.ValidString(path) {
		return errors.New("JSON Pointer must contain valid UTF-8")
	}

	if path == "" {
		return nil
	}

	if path[0] != '/' {
		return errors.New("non-root JSON Pointer must begin with '/'")
	}

	for i := 0; i < len(path); i++ {
		if path[i] != '~' {
			continue
		}

		if i+1 >= len(path) {
			return errors.New("JSON Pointer contains incomplete escape sequence")
		}

		next := path[i+1]
		if next != '0' && next != '1' {
			return errors.New("JSON Pointer contains invalid escape sequence")
		}

		i++
	}

	return nil
}

type InvariantDefinition struct {
	id          InvariantID
	targetID    TargetID
	observation ObservationPhase
	path        string
	operator    InvariantOperator
	expected    *JSONValue
}

func NewInvariantDefinition(
	id InvariantID,
	targetID TargetID,
	phase ObservationPhase,
	path string,
	operator InvariantOperator,
	expected *JSONValue,
) (InvariantDefinition, error) {
	if id == "" {
		return InvariantDefinition{}, errors.New("invariant ID is required")
	}

	if targetID == "" {
		return InvariantDefinition{}, errors.New("target ID is required")
	}

	if phase != ObservationInitial && phase != ObservationFinal {
		return InvariantDefinition{}, errors.New("invalid observation phase")
	}

	if err := validateJSONPointer(path); err != nil {
		return InvariantDefinition{}, err
	}

	if !operator.IsValid() {
		return InvariantDefinition{}, errors.New("invalid invariant operator")
	}

	if operator == OperatorExists {
		if expected != nil {
			return InvariantDefinition{}, errors.New("exists operator must not have an expected value")
		}
	} else {
		if expected == nil {
			return InvariantDefinition{}, errors.New("comparison operator requires an expected value")
		}

		if !expected.IsValid() {
			return InvariantDefinition{}, errors.New("expected value must be valid JSON")
		}

		if isNumericOperator(operator) && expected.Kind() != JSONKindNumber {
			return InvariantDefinition{}, errors.New("numeric operator requires a numeric expected value")
		}
	}

	result := InvariantDefinition{
		id:          id,
		targetID:    targetID,
		observation: phase,
		path:        path,
		operator:    operator,
	}

	if expected != nil {
		value := cloneJSONValue(*expected)
		result.expected = &value
	}

	return result, nil
}

func (d InvariantDefinition) ID() InvariantID {
	return d.id
}

func (d InvariantDefinition) TargetID() TargetID {
	return d.targetID
}

func (d InvariantDefinition) Observation() ObservationPhase {
	return d.observation
}

func (d InvariantDefinition) Path() string {
	return d.path
}

func (d InvariantDefinition) Operator() InvariantOperator {
	return d.operator
}

func (d InvariantDefinition) Expected() (JSONValue, bool) {
	if d.expected == nil {
		return JSONValue{}, false
	}

	return cloneJSONValue(*d.expected), true
}

type InvariantStatus string

const (
	InvariantPassed InvariantStatus = "PASS"
	InvariantFailed InvariantStatus = "FAIL"
	InvariantError  InvariantStatus = "ERROR"
)

func (s InvariantStatus) IsValid() bool {
	switch s {
	case InvariantPassed, InvariantFailed, InvariantError:
		return true
	default:
		return false
	}
}

type InvariantResult struct {
	invariantID   InvariantID
	status        InvariantStatus
	actual        *JSONValue
	expected      *JSONValue
	errorCategory ErrorCategory
}

func NewInvariantResult(
	id InvariantID,
	status InvariantStatus,
	actual *JSONValue,
	expected *JSONValue,
	category ErrorCategory,
) (InvariantResult, error) {
	if id == "" {
		return InvariantResult{}, errors.New("invariant ID is required")
	}

	if !status.IsValid() {
		return InvariantResult{}, errors.New("invalid invariant status")
	}

	if actual != nil && !actual.IsValid() {
		return InvariantResult{}, errors.New("actual value must be valid JSON")
	}

	if expected != nil && !expected.IsValid() {
		return InvariantResult{}, errors.New("expected value must be valid JSON")
	}

	switch status {
	case InvariantPassed, InvariantFailed:
		if category != "" {
			return InvariantResult{}, errors.New("PASS and FAIL must not contain an error category")
		}
	case InvariantError:
		if !category.IsValid() {
			return InvariantResult{}, errors.New("ERROR requires a valid error category")
		}
	}

	result := InvariantResult{
		invariantID:   id,
		status:        status,
		errorCategory: category,
	}

	if actual != nil {
		value := cloneJSONValue(*actual)
		result.actual = &value
	}

	if expected != nil {
		value := cloneJSONValue(*expected)
		result.expected = &value
	}

	return result, nil
}

func (r InvariantResult) InvariantID() InvariantID {
	return r.invariantID
}

func (r InvariantResult) Status() InvariantStatus {
	return r.status
}

func (r InvariantResult) Actual() (JSONValue, bool) {
	if r.actual == nil {
		return JSONValue{}, false
	}

	return cloneJSONValue(*r.actual), true
}

func (r InvariantResult) Expected() (JSONValue, bool) {
	if r.expected == nil {
		return JSONValue{}, false
	}

	return cloneJSONValue(*r.expected), true
}

func (r InvariantResult) ErrorCategory() (ErrorCategory, bool) {
	if r.status != InvariantError || !r.errorCategory.IsValid() {
		return "", false
	}

	return r.errorCategory, true
}
