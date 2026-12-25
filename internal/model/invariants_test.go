package model

import "testing"

func TestInvariantOperatorValidity(t *testing.T) {
	valid := []InvariantOperator{
		OperatorEQ,
		OperatorNEQ,
		OperatorGT,
		OperatorGTE,
		OperatorLT,
		OperatorLTE,
		OperatorExists,
	}

	for _, operator := range valid {
		if !operator.IsValid() {
			t.Errorf("operator %q must be valid", operator)
		}
	}

	if InvariantOperator("invalid").IsValid() {
		t.Fatal("unknown operator must be invalid")
	}
}

func TestJSONPointerValidation(t *testing.T) {
	valid := []string{
		"",
		"/",
		"/name",
		"/user/name",
		"/a~0b",
		"/a~1b",
		"/items/0",
		"/items/10",
		"/~0~1",
		"/-",
	}

	for _, path := range valid {
		if err := validateJSONPointer(path); err != nil {
			t.Errorf("valid pointer %q rejected: %v", path, err)
		}
	}

	invalid := []string{
		"root",
		"name/value",
		"~0",
		"/name~",
		"/name~2",
		"/name~x",
	}

	for _, path := range invalid {
		if err := validateJSONPointer(path); err == nil {
			t.Errorf("invalid pointer %q accepted", path)
		}
	}
}

func TestNewInvariantDefinition(t *testing.T) {
	expected := NewJSONString("active")

	definition, err := NewInvariantDefinition(
		InvariantID("invariant-1"),
		TargetID("target-1"),
		ObservationFinal,
		"/status",
		OperatorEQ,
		&expected,
	)
	if err != nil {
		t.Fatal(err)
	}

	if definition.ID() != InvariantID("invariant-1") {
		t.Fatal("unexpected invariant ID")
	}

	if definition.TargetID() != TargetID("target-1") {
		t.Fatal("unexpected target ID")
	}

	if definition.Observation() != ObservationFinal {
		t.Fatal("unexpected observation phase")
	}

	if definition.Path() != "/status" {
		t.Fatal("unexpected JSON Pointer")
	}

	if definition.Operator() != OperatorEQ {
		t.Fatal("unexpected operator")
	}

	actualExpected, ok := definition.Expected()
	if !ok {
		t.Fatal("expected value must be present")
	}

	value, ok := actualExpected.StringValue()
	if !ok || value != "active" {
		t.Fatal("unexpected expected value")
	}
}

func TestInvariantDefinitionExistsSemantics(t *testing.T) {
	definition, err := NewInvariantDefinition(
		InvariantID("invariant-1"),
		TargetID("target-1"),
		ObservationInitial,
		"",
		OperatorExists,
		nil,
	)
	if err != nil {
		t.Fatal(err)
	}

	if definition.Path() != "" {
		t.Fatal("empty JSON Pointer must address the root")
	}

	if _, ok := definition.Expected(); ok {
		t.Fatal("exists operator must not have an expected value")
	}

	nullValue := NewJSONNull()

	withNull, err := NewInvariantDefinition(
		InvariantID("invariant-2"),
		TargetID("target-1"),
		ObservationFinal,
		"/value",
		OperatorEQ,
		&nullValue,
	)
	if err != nil {
		t.Fatal(err)
	}

	value, ok := withNull.Expected()
	if !ok || !value.IsNull() {
		t.Fatal("explicit null must remain distinct from absent expected value")
	}
}

func TestInvariantDefinitionRejectsInvalidValues(t *testing.T) {
	stringValue := NewJSONString("10")
	numberValue, err := NewJSONNumber("10")
	if err != nil {
		t.Fatal(err)
	}
	invalidValue := JSONValue{}

	tests := []struct {
		name     string
		id       InvariantID
		target   TargetID
		phase    ObservationPhase
		path     string
		operator InvariantOperator
		expected *JSONValue
	}{
		{"missing ID", "", "target", ObservationFinal, "/x", OperatorEQ, &stringValue},
		{"missing target", "id", "", ObservationFinal, "/x", OperatorEQ, &stringValue},
		{"invalid phase", "id", "target", "INVALID", "/x", OperatorEQ, &stringValue},
		{"invalid pointer", "id", "target", ObservationFinal, "x", OperatorEQ, &stringValue},
		{"invalid escape", "id", "target", ObservationFinal, "/x~2", OperatorEQ, &stringValue},
		{"invalid operator", "id", "target", ObservationFinal, "/x", "invalid", &stringValue},
		{"missing expected", "id", "target", ObservationFinal, "/x", OperatorEQ, nil},
		{"exists with expected", "id", "target", ObservationFinal, "/x", OperatorExists, &stringValue},
		{"invalid expected", "id", "target", ObservationFinal, "/x", OperatorEQ, &invalidValue},
		{"numeric operator with string", "id", "target", ObservationFinal, "/x", OperatorGT, &stringValue},
		{"numeric operator with null", "id", "target", ObservationFinal, "/x", OperatorLT, nil},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			_, err := NewInvariantDefinition(
				test.id,
				test.target,
				test.phase,
				test.path,
				test.operator,
				test.expected,
			)
			if err == nil {
				t.Fatal("expected validation error")
			}
		})
	}

	_, err = NewInvariantDefinition(
		"id",
		"target",
		ObservationFinal,
		"/x",
		OperatorGT,
		&numberValue,
	)
	if err != nil {
		t.Fatalf("numeric expected value must be accepted: %v", err)
	}
}

func TestInvariantDefinitionCopiesExpectedValue(t *testing.T) {
	expected := NewJSONString("original")

	definition, err := NewInvariantDefinition(
		"invariant-1",
		"target-1",
		ObservationFinal,
		"/status",
		OperatorEQ,
		&expected,
	)
	if err != nil {
		t.Fatal(err)
	}

	expected = NewJSONString("changed")

	value, ok := definition.Expected()
	if !ok {
		t.Fatal("expected value disappeared")
	}

	text, ok := value.StringValue()
	if !ok || text != "original" {
		t.Fatal("constructor retained caller-owned value")
	}
}

func TestInvariantResultValidStatuses(t *testing.T) {
	actual, err := NewJSONNumber("10")
	if err != nil {
		t.Fatal(err)
	}
	expected, err := NewJSONNumber("10")
	if err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		name     string
		status   InvariantStatus
		category ErrorCategory
	}{
		{"pass", InvariantPassed, ""},
		{"fail", InvariantFailed, ""},
		{"error", InvariantError, ErrorEvaluation},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			result, err := NewInvariantResult(
				"invariant-1",
				test.status,
				&actual,
				&expected,
				test.category,
			)
			if err != nil {
				t.Fatal(err)
			}

			if result.Status() != test.status {
				t.Fatal("unexpected result status")
			}

			if result.InvariantID() != InvariantID("invariant-1") {
				t.Fatal("unexpected invariant ID")
			}
		})
	}
}

func TestInvariantResultRejectsInvalidValues(t *testing.T) {
	value := NewJSONNull()
	invalid := JSONValue{}

	tests := []struct {
		name     string
		id       InvariantID
		status   InvariantStatus
		actual   *JSONValue
		expected *JSONValue
		category ErrorCategory
	}{
		{"missing ID", "", InvariantPassed, nil, nil, ""},
		{"invalid status", "id", "UNKNOWN", nil, nil, ""},
		{"pass with category", "id", InvariantPassed, nil, nil, ErrorEvaluation},
		{"fail with category", "id", InvariantFailed, nil, nil, ErrorEvaluation},
		{"error without category", "id", InvariantError, nil, nil, ""},
		{"error with invalid category", "id", InvariantError, nil, nil, "RAW_ERROR"},
		{"invalid actual", "id", InvariantPassed, &invalid, nil, ""},
		{"invalid expected", "id", InvariantFailed, nil, &invalid, ""},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			_, err := NewInvariantResult(
				test.id,
				test.status,
				test.actual,
				test.expected,
				test.category,
			)
			if err == nil {
				t.Fatal("expected validation error")
			}
		})
	}

	_, err := NewInvariantResult(
		"id",
		InvariantPassed,
		&value,
		nil,
		"",
	)
	if err != nil {
		t.Fatalf("explicit null must be accepted: %v", err)
	}
}

func TestInvariantResultCopiesPointerInputs(t *testing.T) {
	actual := NewJSONString("actual")
	expected := NewJSONString("expected")

	result, err := NewInvariantResult(
		"invariant-1",
		InvariantPassed,
		&actual,
		&expected,
		"",
	)
	if err != nil {
		t.Fatal(err)
	}

	actual = NewJSONString("changed-actual")
	expected = NewJSONString("changed-expected")

	gotActual, ok := result.Actual()
	if !ok {
		t.Fatal("actual value must remain present")
	}

	actualText, _ := gotActual.StringValue()
	if actualText != "actual" {
		t.Fatal("actual value was not copied")
	}

	gotExpected, ok := result.Expected()
	if !ok {
		t.Fatal("expected value must remain present")
	}

	expectedText, _ := gotExpected.StringValue()
	if expectedText != "expected" {
		t.Fatal("expected value was not copied")
	}
}

func TestInvariantResultPreservesAbsentValues(t *testing.T) {
	result, err := NewInvariantResult(
		"invariant-1",
		InvariantError,
		nil,
		nil,
		ErrorEvaluation,
	)
	if err != nil {
		t.Fatal(err)
	}

	if _, ok := result.Actual(); ok {
		t.Fatal("absent actual value must remain absent")
	}

	if _, ok := result.Expected(); ok {
		t.Fatal("absent expected value must remain absent")
	}

	if category, ok := result.ErrorCategory(); !ok || category != ErrorEvaluation {
		t.Fatal("error category must be available")
	}
}
