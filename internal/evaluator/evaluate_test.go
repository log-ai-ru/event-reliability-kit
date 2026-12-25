package evaluator

import (
	"testing"
	"time"

	"github.com/log-ai-ru/event-reliability-kit/internal/model"
)

func testJSON(t *testing.T, raw string) model.JSONValue {
	t.Helper()
	value, err := model.ParseJSONValue([]byte(raw), 4096)
	if err != nil {
		t.Fatal(err)
	}
	return value
}

func testDefinition(
	t *testing.T,
	id string,
	path string,
	operator model.InvariantOperator,
	expected *model.JSONValue,
) model.InvariantDefinition {
	t.Helper()
	definition, err := model.NewInvariantDefinition(
		model.InvariantID(id),
		model.TargetID("target"),
		model.ObservationFinal,
		path,
		operator,
		expected,
	)
	if err != nil {
		t.Fatal(err)
	}
	return definition
}

func testObservation(t *testing.T, raw string) model.Observation {
	t.Helper()
	observation, err := model.NewAcquiredObservation(
		model.TargetID("target"),
		"",
		testJSON(t, raw),
		time.Now(),
	)
	if err != nil {
		t.Fatal(err)
	}
	return observation
}

func TestEvaluatorOperators(t *testing.T) {
	expected := testJSON(t, "10")
	definitions := []model.InvariantDefinition{
		testDefinition(t, "eq", "/number", model.OperatorEQ, &expected),
		testDefinition(t, "neq", "/number", model.OperatorNEQ, &expected),
		testDefinition(t, "gt", "/number", model.OperatorGT, &expected),
		testDefinition(t, "gte", "/number", model.OperatorGTE, &expected),
		testDefinition(t, "lt", "/number", model.OperatorLT, &expected),
		testDefinition(t, "lte", "/number", model.OperatorLTE, &expected),
		testDefinition(t, "exists", "/null", model.OperatorExists, nil),
	}

	results, err := (DefaultEvaluator{}).Evaluate(definitions, ObservationSet{
		Final: map[model.TargetID]model.Observation{
			"target": testObservation(t, `{"number":10.0,"null":null}`),
		},
	})
	if err != nil {
		t.Fatal(err)
	}

	want := []model.InvariantStatus{
		model.InvariantPassed,
		model.InvariantFailed,
		model.InvariantFailed,
		model.InvariantPassed,
		model.InvariantFailed,
		model.InvariantPassed,
		model.InvariantPassed,
	}

	for i, result := range results {
		if result.Status() != want[i] {
			t.Errorf("%s: got %s, want %s", result.InvariantID(), result.Status(), want[i])
		}
	}
}

func TestEvaluatorExactNumericComparison(t *testing.T) {
	expected := testJSON(t, "1")
	definition := testDefinition(t, "exact", "/value", model.OperatorGT, &expected)

	results, err := (DefaultEvaluator{}).Evaluate([]model.InvariantDefinition{definition}, ObservationSet{
		Final: map[model.TargetID]model.Observation{
			"target": testObservation(t, `{"value":1.0000000000000000000000000000000001}`),
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	if results[0].Status() != model.InvariantPassed {
		t.Fatalf("exact comparison failed: %s", results[0].Status())
	}
}

func TestEvaluatorObjectEqualityIgnoresKeyOrder(t *testing.T) {
	expected := testJSON(t, `{"a":1,"b":{"c":true}}`)
	definition := testDefinition(t, "object", "/value", model.OperatorEQ, &expected)

	results, err := (DefaultEvaluator{}).Evaluate([]model.InvariantDefinition{definition}, ObservationSet{
		Final: map[model.TargetID]model.Observation{
			"target": testObservation(t, `{"value":{"b":{"c":true},"a":1.0}}`),
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	if results[0].Status() != model.InvariantPassed {
		t.Fatalf("object equality failed: %s", results[0].Status())
	}
}

func TestEvaluatorDistinguishesMissingAndNull(t *testing.T) {
	definitions := []model.InvariantDefinition{
		testDefinition(t, "null", "/present", model.OperatorExists, nil),
		testDefinition(t, "missing", "/absent", model.OperatorExists, nil),
	}

	results, err := (DefaultEvaluator{}).Evaluate(definitions, ObservationSet{
		Final: map[model.TargetID]model.Observation{
			"target": testObservation(t, `{"present":null}`),
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	if results[0].Status() != model.InvariantPassed {
		t.Fatalf("explicit null must exist: %s", results[0].Status())
	}
	if results[1].Status() != model.InvariantFailed {
		t.Fatalf("missing field must not exist: %s", results[1].Status())
	}
}

func TestEvaluatorMissingObservationProducesError(t *testing.T) {
	definition := testDefinition(t, "missing-observation", "", model.OperatorExists, nil)

	results, err := (DefaultEvaluator{}).Evaluate([]model.InvariantDefinition{definition}, ObservationSet{})
	if err != nil {
		t.Fatal(err)
	}
	if results[0].Status() != model.InvariantError {
		t.Fatalf("got %s, want ERROR", results[0].Status())
	}
	if category, ok := results[0].ErrorCategory(); !ok || category != model.ErrorObservationInvalid {
		t.Fatalf("unexpected error category: %q, %v", category, ok)
	}
}

func TestEvaluatorRejectsDuplicateInvariantIDs(t *testing.T) {
	definition := testDefinition(t, "duplicate", "", model.OperatorExists, nil)

	_, err := (DefaultEvaluator{}).Evaluate(
		[]model.InvariantDefinition{definition, definition},
		ObservationSet{},
	)
	if err == nil {
		t.Fatal("expected duplicate invariant ID error")
	}
}
