package evidence

import (
	"errors"
	"sort"

	"github.com/log-ai-ru/event-reliability-kit/internal/model"
)

type PlannedLogicalEvent struct {
	eventID      model.EventID
	version      uint64
	logicalOrder uint64
	payload      model.JSONValue
}

func NewPlannedLogicalEvent(
	eventID model.EventID,
	version uint64,
	logicalOrder uint64,
	payload model.JSONValue,
) (PlannedLogicalEvent, error) {
	if eventID == "" || version == 0 || logicalOrder == 0 || !payload.IsValid() {
		return PlannedLogicalEvent{}, errors.New("invalid planned logical event")
	}

	return PlannedLogicalEvent{
		eventID:      eventID,
		version:      version,
		logicalOrder: logicalOrder,
		payload:      payload,
	}, nil
}

func (e PlannedLogicalEvent) EventID() model.EventID {
	return e.eventID
}

func (e PlannedLogicalEvent) Version() uint64 {
	return e.version
}

func (e PlannedLogicalEvent) LogicalOrder() uint64 {
	return e.logicalOrder
}

func (e PlannedLogicalEvent) Payload() model.JSONValue {
	return e.payload
}

type PlannedStep struct {
	scenarioStep uint64
	eventID      model.EventID
	targetID     model.TargetID
	order        uint64
}

func NewPlannedStep(
	scenarioStep uint64,
	eventID model.EventID,
	targetID model.TargetID,
	order uint64,
) (PlannedStep, error) {
	if scenarioStep == 0 || eventID == "" || targetID == "" || order == 0 {
		return PlannedStep{}, errors.New("invalid planned step")
	}

	return PlannedStep{
		scenarioStep: scenarioStep,
		eventID:      eventID,
		targetID:     targetID,
		order:        order,
	}, nil
}

func (s PlannedStep) ScenarioStep() uint64 {
	return s.scenarioStep
}

func (s PlannedStep) EventID() model.EventID {
	return s.eventID
}

func (s PlannedStep) TargetID() model.TargetID {
	return s.targetID
}

func (s PlannedStep) Order() uint64 {
	return s.order
}

type BarrierPlan struct {
	participantCount uint64
	releaseTogether  bool
}

func NewBarrierPlan(participantCount uint64, releaseTogether bool) (BarrierPlan, error) {
	if participantCount == 0 {
		return BarrierPlan{}, errors.New("barrier participant count must be positive")
	}

	return BarrierPlan{
		participantCount: participantCount,
		releaseTogether:  releaseTogether,
	}, nil
}

func (b BarrierPlan) ParticipantCount() uint64 {
	return b.participantCount
}

func (b BarrierPlan) ReleaseTogether() bool {
	return b.releaseTogether
}

type ConcurrencyGroup struct {
	groupID              string
	scenarioSteps        []uint64
	workerCount          uint64
	barrier              BarrierPlan
	minOverlapAttempts   uint64
	minOverlapDurationNS uint64
}

func NewConcurrencyGroup(
	groupID string,
	scenarioSteps []uint64,
	workerCount uint64,
	barrier BarrierPlan,
	minOverlapAttempts uint64,
	minOverlapDurationNS uint64,
) (ConcurrencyGroup, error) {
	if groupID == "" || len(scenarioSteps) == 0 {
		return ConcurrencyGroup{}, errors.New("concurrency group identity and steps are required")
	}
	if workerCount == 0 || uint64(len(scenarioSteps)) != workerCount {
		return ConcurrencyGroup{}, errors.New("concurrency group worker count must match its steps")
	}
	if barrier.participantCount != workerCount {
		return ConcurrencyGroup{}, errors.New("barrier participant count must match worker count")
	}
	if minOverlapAttempts < 2 || minOverlapAttempts > workerCount {
		return ConcurrencyGroup{}, errors.New("invalid minimum overlap attempts")
	}
	if minOverlapDurationNS == 0 {
		return ConcurrencyGroup{}, errors.New("minimum overlap duration must be positive")
	}

	steps := append([]uint64(nil), scenarioSteps...)
	seen := make(map[uint64]struct{}, len(steps))
	for _, step := range steps {
		if step == 0 {
			return ConcurrencyGroup{}, errors.New("concurrency group contains an invalid step")
		}
		if _, exists := seen[step]; exists {
			return ConcurrencyGroup{}, errors.New("concurrency group contains duplicate steps")
		}
		seen[step] = struct{}{}
	}

	return ConcurrencyGroup{
		groupID:              groupID,
		scenarioSteps:        steps,
		workerCount:          workerCount,
		barrier:              barrier,
		minOverlapAttempts:   minOverlapAttempts,
		minOverlapDurationNS: minOverlapDurationNS,
	}, nil
}

func (g ConcurrencyGroup) GroupID() string {
	return g.groupID
}

func (g ConcurrencyGroup) ScenarioSteps() []uint64 {
	return append([]uint64(nil), g.scenarioSteps...)
}

func (g ConcurrencyGroup) WorkerCount() uint64 {
	return g.workerCount
}

func (g ConcurrencyGroup) Barrier() BarrierPlan {
	return g.barrier
}

func (g ConcurrencyGroup) MinOverlapAttempts() uint64 {
	return g.minOverlapAttempts
}

func (g ConcurrencyGroup) MinOverlapDurationNS() uint64 {
	return g.minOverlapDurationNS
}

type ScenarioConstraints struct {
	maxDurationNS uint64
	maxDeliveries uint64
}

func NewScenarioConstraints(
	maxDurationNS uint64,
	maxDeliveries uint64,
) (ScenarioConstraints, error) {
	if maxDurationNS == 0 || maxDeliveries == 0 {
		return ScenarioConstraints{}, errors.New("scenario constraints must be positive")
	}

	return ScenarioConstraints{
		maxDurationNS: maxDurationNS,
		maxDeliveries: maxDeliveries,
	}, nil
}

func (c ScenarioConstraints) MaxDurationNS() uint64 {
	return c.maxDurationNS
}

func (c ScenarioConstraints) MaxDeliveries() uint64 {
	return c.maxDeliveries
}

type ScenarioPlanEvidence struct {
	scenarioType      string
	events            []PlannedLogicalEvent
	steps             []PlannedStep
	concurrencyGroups []ConcurrencyGroup
	constraints       ScenarioConstraints
}

func NewScenarioPlanEvidence(
	scenarioType string,
	events []PlannedLogicalEvent,
	steps []PlannedStep,
	concurrencyGroups []ConcurrencyGroup,
	constraints ScenarioConstraints,
) (ScenarioPlanEvidence, error) {
	if !validScenarioType(scenarioType) {
		return ScenarioPlanEvidence{}, errors.New("unsupported scenario type")
	}
	if len(events) == 0 || len(steps) == 0 {
		return ScenarioPlanEvidence{}, errors.New("scenario plan requires events and steps")
	}
	if constraints.maxDurationNS == 0 || constraints.maxDeliveries == 0 {
		return ScenarioPlanEvidence{}, errors.New("invalid scenario constraints")
	}
	if uint64(len(steps)) > constraints.maxDeliveries {
		return ScenarioPlanEvidence{}, errors.New("planned steps exceed maximum deliveries")
	}

	eventIDs := make(map[model.EventID]struct{}, len(events))
	logicalOrders := make(map[uint64]struct{}, len(events))
	for _, event := range events {
		if event.eventID == "" || event.version == 0 ||
			event.logicalOrder == 0 || !event.payload.IsValid() {
			return ScenarioPlanEvidence{}, errors.New("invalid logical event in scenario plan")
		}
		if _, exists := eventIDs[event.eventID]; exists {
			return ScenarioPlanEvidence{}, errors.New("duplicate logical event identifier")
		}
		if _, exists := logicalOrders[event.logicalOrder]; exists {
			return ScenarioPlanEvidence{}, errors.New("duplicate logical event order")
		}
		eventIDs[event.eventID] = struct{}{}
		logicalOrders[event.logicalOrder] = struct{}{}
	}

	stepIDs := make(map[uint64]struct{}, len(steps))
	stepOrders := make(map[uint64]struct{}, len(steps))
	for _, step := range steps {
		if step.scenarioStep == 0 || step.eventID == "" ||
			step.targetID == "" || step.order == 0 {
			return ScenarioPlanEvidence{}, errors.New("invalid step in scenario plan")
		}
		if _, exists := eventIDs[step.eventID]; !exists {
			return ScenarioPlanEvidence{}, errors.New("planned step references an unknown event")
		}
		if _, exists := stepIDs[step.scenarioStep]; exists {
			return ScenarioPlanEvidence{}, errors.New("duplicate scenario step identifier")
		}
		if _, exists := stepOrders[step.order]; exists {
			return ScenarioPlanEvidence{}, errors.New("duplicate planned step order")
		}
		stepIDs[step.scenarioStep] = struct{}{}
		stepOrders[step.order] = struct{}{}
	}

	groupIDs := make(map[string]struct{}, len(concurrencyGroups))
	groupedSteps := make(map[uint64]struct{})
	for _, group := range concurrencyGroups {
		if group.groupID == "" {
			return ScenarioPlanEvidence{}, errors.New("invalid concurrency group identifier")
		}
		if _, exists := groupIDs[group.groupID]; exists {
			return ScenarioPlanEvidence{}, errors.New("duplicate concurrency group identifier")
		}
		groupIDs[group.groupID] = struct{}{}

		if group.workerCount == 0 ||
			uint64(len(group.scenarioSteps)) != group.workerCount ||
			group.barrier.participantCount != group.workerCount ||
			group.minOverlapAttempts < 2 ||
			group.minOverlapAttempts > group.workerCount ||
			group.minOverlapDurationNS == 0 {
			return ScenarioPlanEvidence{}, errors.New("invalid concurrency group configuration")
		}

		localSteps := make(map[uint64]struct{}, len(group.scenarioSteps))
		for _, step := range group.scenarioSteps {
			if _, exists := stepIDs[step]; !exists {
				return ScenarioPlanEvidence{}, errors.New("concurrency group references an unknown step")
			}
			if _, exists := localSteps[step]; exists {
				return ScenarioPlanEvidence{}, errors.New("duplicate step in concurrency group")
			}
			if _, exists := groupedSteps[step]; exists {
				return ScenarioPlanEvidence{}, errors.New("step belongs to multiple concurrency groups")
			}
			localSteps[step] = struct{}{}
			groupedSteps[step] = struct{}{}
		}
	}

	eventCopy := append([]PlannedLogicalEvent(nil), events...)
	stepCopy := append([]PlannedStep(nil), steps...)
	groupCopy := make([]ConcurrencyGroup, len(concurrencyGroups))
	for i, group := range concurrencyGroups {
		groupCopy[i] = group
		groupCopy[i].scenarioSteps = append([]uint64(nil), group.scenarioSteps...)
	}

	sort.Slice(eventCopy, func(i, j int) bool {
		return eventCopy[i].logicalOrder < eventCopy[j].logicalOrder
	})
	sort.Slice(stepCopy, func(i, j int) bool {
		return stepCopy[i].order < stepCopy[j].order
	})

	return ScenarioPlanEvidence{
		scenarioType:      scenarioType,
		events:            eventCopy,
		steps:             stepCopy,
		concurrencyGroups: groupCopy,
		constraints:       constraints,
	}, nil
}

func validScenarioType(value string) bool {
	switch value {
	case "duplicate", "out-of-order", "ambiguous-ack", "concurrent":
		return true
	default:
		return false
	}
}

func (p ScenarioPlanEvidence) ScenarioType() string {
	return p.scenarioType
}

func (p ScenarioPlanEvidence) Events() []PlannedLogicalEvent {
	return append([]PlannedLogicalEvent(nil), p.events...)
}

func (p ScenarioPlanEvidence) Steps() []PlannedStep {
	return append([]PlannedStep(nil), p.steps...)
}

func (p ScenarioPlanEvidence) ConcurrencyGroups() []ConcurrencyGroup {
	groups := make([]ConcurrencyGroup, len(p.concurrencyGroups))
	for i, group := range p.concurrencyGroups {
		groups[i] = group
		groups[i].scenarioSteps = append([]uint64(nil), group.scenarioSteps...)
	}
	return groups
}

func (p ScenarioPlanEvidence) Constraints() ScenarioConstraints {
	return p.constraints
}
