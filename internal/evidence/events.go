package evidence

type EventType string

const (
	EventRunStarted             EventType = "RunStarted"
	EventScenarioPlanned        EventType = "ScenarioPlanned"
	EventScenarioStarted        EventType = "ScenarioStarted"
	EventObservationRecorded    EventType = "ObservationRecorded"
	EventDeliverySkipped        EventType = "DeliverySkipped"
	EventDeliveryStarted        EventType = "DeliveryStarted"
	EventDeliveryCompleted      EventType = "DeliveryCompleted"
	EventDeliveryInterrupted    EventType = "DeliveryInterrupted"
	EventFaultInjectionRecorded EventType = "FaultInjectionRecorded"
	EventScenarioCompleted      EventType = "ScenarioCompleted"
	EventInvariantEvaluated     EventType = "InvariantEvaluated"
	EventRunFinalized           EventType = "RunFinalized"
)

type EventPayload interface {
	eventType() EventType
}
