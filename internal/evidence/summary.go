package evidence

type RunSummary struct {
	plannedAttempts        uint64
	materializedAttempts   uint64
	startedAttempts        uint64
	completedAttempts      uint64
	interruptedAttempts    uint64
	skippedAttempts        uint64
	unmaterializedAttempts uint64
}

func newRunSummary(
	planned uint64,
	materialized uint64,
	started uint64,
	completed uint64,
	interrupted uint64,
	skipped uint64,
	unmaterialized uint64,
) RunSummary {
	return RunSummary{
		plannedAttempts:        planned,
		materializedAttempts:   materialized,
		startedAttempts:        started,
		completedAttempts:      completed,
		interruptedAttempts:    interrupted,
		skippedAttempts:        skipped,
		unmaterializedAttempts: unmaterialized,
	}
}

func (s RunSummary) PlannedAttempts() uint64 {
	return s.plannedAttempts
}

func (s RunSummary) MaterializedAttempts() uint64 {
	return s.materializedAttempts
}

func (s RunSummary) StartedAttempts() uint64 {
	return s.startedAttempts
}

func (s RunSummary) CompletedAttempts() uint64 {
	return s.completedAttempts
}

func (s RunSummary) InterruptedAttempts() uint64 {
	return s.interruptedAttempts
}

func (s RunSummary) SkippedAttempts() uint64 {
	return s.skippedAttempts
}

func (s RunSummary) UnmaterializedAttempts() uint64 {
	return s.unmaterializedAttempts
}
