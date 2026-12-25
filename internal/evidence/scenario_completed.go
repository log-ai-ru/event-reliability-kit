package evidence

import (
	"errors"

	"github.com/log-ai-ru/event-reliability-kit/internal/model"
)

type OverlapMeasurement struct {
	groupID                 string
	maxSimultaneousAttempts uint64
	qualifyingDurationNS    uint64
}

func NewOverlapMeasurement(
	groupID string,
	maxSimultaneousAttempts uint64,
	qualifyingDurationNS uint64,
) (OverlapMeasurement, error) {
	if groupID == "" || len(groupID) > 64 {
		return OverlapMeasurement{}, errors.New("invalid overlap group identifier")
	}

	return OverlapMeasurement{
		groupID:                 groupID,
		maxSimultaneousAttempts: maxSimultaneousAttempts,
		qualifyingDurationNS:    qualifyingDurationNS,
	}, nil
}

func (m OverlapMeasurement) GroupID() string {
	return m.groupID
}

func (m OverlapMeasurement) MaxSimultaneousAttempts() uint64 {
	return m.maxSimultaneousAttempts
}

func (m OverlapMeasurement) QualifyingDurationNS() uint64 {
	return m.qualifyingDurationNS
}

type ScenarioCompletedPayload struct {
	status                 model.ScenarioStatus
	plannedAttempts        uint64
	materializedAttempts   uint64
	startedAttempts        uint64
	completedAttempts      uint64
	interruptedAttempts    uint64
	skippedAttempts        uint64
	unmaterializedAttempts uint64
	overlapMeasurements    []OverlapMeasurement
	unmetRequirements      []string
	errorCategory          *model.ErrorCategory
}

func NewScenarioCompletedPayload(
	status model.ScenarioStatus,
	plannedAttempts uint64,
	materializedAttempts uint64,
	startedAttempts uint64,
	completedAttempts uint64,
	interruptedAttempts uint64,
	skippedAttempts uint64,
	unmaterializedAttempts uint64,
	overlapMeasurements []OverlapMeasurement,
	unmetRequirements []string,
	errorCategory *model.ErrorCategory,
) (ScenarioCompletedPayload, error) {
	if !validScenarioStatus(status) {
		return ScenarioCompletedPayload{}, errors.New("invalid scenario status")
	}

	if materializedAttempts > plannedAttempts ||
		unmaterializedAttempts != plannedAttempts-materializedAttempts {
		return ScenarioCompletedPayload{}, errors.New("invalid planned delivery counters")
	}
	if startedAttempts > materializedAttempts ||
		skippedAttempts != materializedAttempts-startedAttempts {
		return ScenarioCompletedPayload{}, errors.New("invalid materialized delivery counters")
	}
	if completedAttempts > startedAttempts ||
		interruptedAttempts != startedAttempts-completedAttempts {
		return ScenarioCompletedPayload{}, errors.New("invalid started delivery counters")
	}

	if errorCategory != nil && !errorCategory.IsValid() {
		return ScenarioCompletedPayload{}, errors.New("invalid scenario error category")
	}

	measurements := append([]OverlapMeasurement(nil), overlapMeasurements...)
	seenGroups := make(map[string]struct{}, len(measurements))
	for _, measurement := range measurements {
		if measurement.groupID == "" || len(measurement.groupID) > 64 {
			return ScenarioCompletedPayload{}, errors.New("invalid overlap measurement")
		}
		if _, exists := seenGroups[measurement.groupID]; exists {
			return ScenarioCompletedPayload{}, errors.New("duplicate overlap measurement group")
		}
		seenGroups[measurement.groupID] = struct{}{}
	}

	requirements := append([]string(nil), unmetRequirements...)
	seenRequirements := make(map[string]struct{}, len(requirements))
	for _, requirement := range requirements {
		if !validReasonCode(requirement) {
			return ScenarioCompletedPayload{}, errors.New("invalid unmet requirement code")
		}
		if _, exists := seenRequirements[requirement]; exists {
			return ScenarioCompletedPayload{}, errors.New("duplicate unmet requirement")
		}
		seenRequirements[requirement] = struct{}{}
	}

	return ScenarioCompletedPayload{
		status:                 status,
		plannedAttempts:        plannedAttempts,
		materializedAttempts:   materializedAttempts,
		startedAttempts:        startedAttempts,
		completedAttempts:      completedAttempts,
		interruptedAttempts:    interruptedAttempts,
		skippedAttempts:        skippedAttempts,
		unmaterializedAttempts: unmaterializedAttempts,
		overlapMeasurements:    measurements,
		unmetRequirements:      requirements,
		errorCategory:          cloneErrorCategory(errorCategory),
	}, nil
}

func validScenarioStatus(status model.ScenarioStatus) bool {
	switch status {
	case model.ScenarioPassed,
		model.ScenarioFailed,
		model.ScenarioError,
		model.ScenarioSkipped:
		return true
	default:
		return false
	}
}

func (p ScenarioCompletedPayload) Status() model.ScenarioStatus {
	return p.status
}

func (p ScenarioCompletedPayload) PlannedAttempts() uint64 {
	return p.plannedAttempts
}

func (p ScenarioCompletedPayload) MaterializedAttempts() uint64 {
	return p.materializedAttempts
}

func (p ScenarioCompletedPayload) StartedAttempts() uint64 {
	return p.startedAttempts
}

func (p ScenarioCompletedPayload) CompletedAttempts() uint64 {
	return p.completedAttempts
}

func (p ScenarioCompletedPayload) InterruptedAttempts() uint64 {
	return p.interruptedAttempts
}

func (p ScenarioCompletedPayload) SkippedAttempts() uint64 {
	return p.skippedAttempts
}

func (p ScenarioCompletedPayload) UnmaterializedAttempts() uint64 {
	return p.unmaterializedAttempts
}

func (p ScenarioCompletedPayload) OverlapMeasurements() []OverlapMeasurement {
	return append([]OverlapMeasurement(nil), p.overlapMeasurements...)
}

func (p ScenarioCompletedPayload) UnmetRequirements() []string {
	return append([]string(nil), p.unmetRequirements...)
}

func (p ScenarioCompletedPayload) ErrorCategory() (model.ErrorCategory, bool) {
	if p.errorCategory == nil {
		return "", false
	}
	return *p.errorCategory, true
}

func (ScenarioCompletedPayload) eventType() EventType {
	return EventScenarioCompleted
}
