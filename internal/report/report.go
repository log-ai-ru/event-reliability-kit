package report

import (
	"encoding/json"
	"errors"

	"github.com/log-ai-ru/event-reliability-kit/internal/evidence"
	"github.com/log-ai-ru/event-reliability-kit/internal/model"
)

type Scenario struct {
	ID                     model.ScenarioID     `json:"id"`
	Status                 model.ScenarioStatus `json:"status"`
	PlannedAttempts        uint64               `json:"planned_attempts"`
	MaterializedAttempts   uint64               `json:"materialized_attempts"`
	StartedAttempts        uint64               `json:"started_attempts"`
	CompletedAttempts      uint64               `json:"completed_attempts"`
	InterruptedAttempts    uint64               `json:"interrupted_attempts"`
	SkippedAttempts        uint64               `json:"skipped_attempts"`
	UnmaterializedAttempts uint64               `json:"unmaterialized_attempts"`
}

type Invariant struct {
	ID            model.InvariantID       `json:"id"`
	Path          string                  `json:"path"`
	Operator      model.InvariantOperator `json:"operator"`
	Status        model.InvariantStatus   `json:"status"`
	Actual        json.RawMessage         `json:"actual,omitempty"`
	Expected      json.RawMessage         `json:"expected,omitempty"`
	Diagnostic    string                  `json:"diagnostic,omitempty"`
	ErrorCategory model.ErrorCategory     `json:"error_category,omitempty"`
}

type Document struct {
	Version        string                 `json:"report_version"`
	RunID          model.RunID            `json:"run_id"`
	Status         model.ExperimentStatus `json:"status"`
	EvidenceDigest string                 `json:"evidence_digest"`
	Scenarios      []Scenario             `json:"scenarios"`
	Invariants     []Invariant            `json:"invariants"`
	Evidence       json.RawMessage        `json:"evidence"`
}

func NewDocument(
	execution model.ExecutionResult,
	snapshot evidence.Snapshot,
) (Document, error) {
	if execution.RunID() == "" {
		return Document{}, errors.New("execution run ID is required")
	}
	if !execution.Status().IsValid() {
		return Document{}, errors.New("invalid execution status")
	}

	canonical := snapshot.CanonicalJSON()
	if !json.Valid(canonical) {
		return Document{}, errors.New("snapshot contains invalid canonical JSON")
	}

	document := Document{
		Version:        "1.0.0",
		RunID:          execution.RunID(),
		Status:         execution.Status(),
		EvidenceDigest: snapshot.EvidenceDigest(),
		Evidence:       json.RawMessage(canonical),
		Scenarios:      make([]Scenario, 0),
		Invariants:     make([]Invariant, 0),
	}

	for _, result := range execution.ScenarioResults() {
		document.Scenarios = append(document.Scenarios, Scenario{
			ID:                     result.ScenarioID(),
			Status:                 result.Status(),
			PlannedAttempts:        result.PlannedAttempts(),
			MaterializedAttempts:   result.MaterializedAttempts(),
			StartedAttempts:        result.StartedAttempts(),
			CompletedAttempts:      result.CompletedAttempts(),
			InterruptedAttempts:    result.InterruptedAttempts(),
			SkippedAttempts:        result.SkippedAttempts(),
			UnmaterializedAttempts: result.UnmaterializedAttempts(),
		})
	}

	for _, event := range snapshot.Events() {
		payload, ok := event.Payload().(evidence.InvariantEvaluatedPayload)
		if !ok {
			continue
		}

		item := Invariant{
			ID:         payload.InvariantID(),
			Path:       payload.Path(),
			Operator:   payload.Operator(),
			Status:     payload.Result(),
			Diagnostic: payload.Diagnostic(),
		}

		if actual, exists := payload.Actual(); exists {
			encoded, err := json.Marshal(actual)
			if err != nil {
				return Document{}, err
			}
			item.Actual = encoded
		}

		if expected, exists := payload.Expected(); exists {
			encoded, err := json.Marshal(expected)
			if err != nil {
				return Document{}, err
			}
			item.Expected = encoded
		}

		if category, exists := payload.ErrorCategory(); exists {
			item.ErrorCategory = category
		}

		document.Invariants = append(document.Invariants, item)
	}

	return document, nil
}

func (d Document) JSON() ([]byte, error) {
	return json.MarshalIndent(d, "", "  ")
}
