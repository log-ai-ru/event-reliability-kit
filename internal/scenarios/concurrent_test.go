package scenarios

import (
	"testing"
	"time"

	"github.com/log-ai-ru/event-reliability-kit/internal/evidence"
	"github.com/log-ai-ru/event-reliability-kit/internal/model"
)

func TestConcurrentPlannerBuildsBoundedGroup(t *testing.T) {
	input := newConcurrentTestInput(t, `{"min_overlap_attempts":2,"min_overlap_duration":"10ms"}`, 3)

	plan, err := (ConcurrentPlanner{}).BuildPlan(input)
	if err != nil {
		t.Fatal(err)
	}

	evidencePlan := plan.EvidencePlan()
	if evidencePlan.ScenarioType() != "concurrent" {
		t.Fatal("unexpected scenario type")
	}
	if len(evidencePlan.Steps()) != 3 {
		t.Fatalf("expected 3 steps, got %d", len(evidencePlan.Steps()))
	}

	groups := evidencePlan.ConcurrencyGroups()
	if len(groups) != 1 {
		t.Fatalf("expected 1 concurrency group, got %d", len(groups))
	}

	group := groups[0]
	if group.WorkerCount() != 3 {
		t.Fatalf("expected 3 workers, got %d", group.WorkerCount())
	}
	if group.MinOverlapAttempts() != 2 {
		t.Fatalf("expected 2 minimum overlap attempts, got %d", group.MinOverlapAttempts())
	}
	if group.MinOverlapDurationNS() != uint64(10*time.Millisecond) {
		t.Fatalf("unexpected overlap duration: %d", group.MinOverlapDurationNS())
	}
}

func TestConcurrentPlannerRejectsInvalidThresholds(t *testing.T) {
	tests := []struct {
		name       string
		parameters string
	}{
		{"missing attempts", `{"min_overlap_duration":"10ms"}`},
		{"missing duration", `{"min_overlap_attempts":2}`},
		{"attempts below two", `{"min_overlap_attempts":1,"min_overlap_duration":"10ms"}`},
		{"attempts above group size", `{"min_overlap_attempts":4,"min_overlap_duration":"10ms"}`},
		{"zero duration", `{"min_overlap_attempts":2,"min_overlap_duration":"0s"}`},
		{"invalid duration", `{"min_overlap_attempts":2,"min_overlap_duration":"invalid"}`},
		{"fractional attempts", `{"min_overlap_attempts":2.5,"min_overlap_duration":"10ms"}`},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			input := newConcurrentTestInput(t, test.parameters, 3)
			if _, err := (ConcurrentPlanner{}).BuildPlan(input); err == nil {
				t.Fatal("expected planner validation error")
			}
		})
	}
}

func newConcurrentTestInput(t *testing.T, parameters string, count int) ScenarioInput {
	t.Helper()

	events := make([]model.LogicalEvent, 0, count)
	for i := 0; i < count; i++ {
		payload, err := model.ParseJSONValue([]byte(`{"value":1}`), 4096)
		if err != nil {
			t.Fatal(err)
		}

		event, err := model.NewLogicalEvent(
			model.EventID(string(rune('a'+i))),
			1,
			payload,
		)
		if err != nil {
			t.Fatal(err)
		}
		events = append(events, event)
	}

	parameterValue, err := model.ParseJSONValue([]byte(parameters), 4096)
	if err != nil {
		t.Fatal(err)
	}

	constraints, err := evidence.NewScenarioConstraints(
		uint64(time.Second),
		uint64(count),
	)
	if err != nil {
		t.Fatal(err)
	}

	input, err := NewScenarioInput(
		"concurrent",
		events,
		[]model.TargetID{"target-1"},
		parameterValue,
		constraints,
	)
	if err != nil {
		t.Fatal(err)
	}

	return input
}
