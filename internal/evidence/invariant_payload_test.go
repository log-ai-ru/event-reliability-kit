package evidence

import (
	"testing"

	"github.com/log-ai-ru/event-reliability-kit/internal/model"
)

func TestValidJSONPointer(t *testing.T) {
	tests := []struct {
		name  string
		path  string
		valid bool
	}{
		{name: "root", path: "", valid: true},
		{name: "single segment", path: "/status", valid: true},
		{name: "nested", path: "/items/0/status", valid: true},
		{name: "escaped slash", path: "/a~1b", valid: true},
		{name: "escaped tilde", path: "/a~0b", valid: true},
		{name: "invalid prefix", path: "status", valid: false},
		{name: "invalid escape", path: "/a~2b", valid: false},
		{name: "trailing tilde", path: "/a~", valid: false},
		{name: "incomplete pointer", path: "/", valid: true},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := validJSONPointer(test.path); got != test.valid {
				t.Fatalf("validJSONPointer(%q) = %v, want %v", test.path, got, test.valid)
			}
		})
	}
}

func TestInvariantEvaluatedPayloadValidation(t *testing.T) {
	category := model.ErrorEvaluation
	value := model.NewJSONString("expected")

	tests := []struct {
		name      string
		id        model.InvariantID
		path      string
		operator  model.InvariantOperator
		result    model.InvariantStatus
		actual    *model.JSONValue
		expected  *model.JSONValue
		category  *model.ErrorCategory
		wantError bool
	}{
		{
			name:     "valid pass",
			id:       "inv-1",
			path:     "/status",
			operator: model.OperatorEQ,
			result:   model.InvariantPassed,
			expected: &value,
		},
		{
			name:      "invalid path",
			id:        "inv-2",
			path:      "status",
			operator:  model.OperatorEQ,
			result:    model.InvariantPassed,
			expected:  &value,
			wantError: true,
		},
		{
			name:      "exists with expected",
			id:        "inv-3",
			path:      "/status",
			operator:  model.OperatorExists,
			result:    model.InvariantPassed,
			expected:  &value,
			wantError: true,
		},
		{
			name:      "comparison without expected",
			id:        "inv-4",
			path:      "/status",
			operator:  model.OperatorEQ,
			result:    model.InvariantPassed,
			wantError: true,
		},
		{
			name:      "error without category",
			id:        "inv-5",
			path:      "/status",
			operator:  model.OperatorExists,
			result:    model.InvariantError,
			wantError: true,
		},
		{
			name:     "error with category",
			id:       "inv-6",
			path:     "/status",
			operator: model.OperatorExists,
			result:   model.InvariantError,
			category: &category,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			_, err := NewInvariantEvaluatedPayload(
				test.id,
				test.path,
				test.operator,
				test.result,
				test.actual,
				test.expected,
				"",
				test.category,
			)
			if (err != nil) != test.wantError {
				t.Fatalf("error = %v, wantError = %v", err, test.wantError)
			}
		})
	}
}
