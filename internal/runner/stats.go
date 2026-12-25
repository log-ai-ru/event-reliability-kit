package runner

import (
	"github.com/log-ai-ru/event-reliability-kit/internal/evidence"
)

type deliveryStats struct {
	planned           uint64
	materialized      uint64
	started           uint64
	completed         uint64
	interrupted       uint64
	skipped           uint64
	unmaterialized    uint64
	intervals         map[uint64]evidence.OverlapInterval
	overlaps          []evidence.OverlapMeasurement
	unmet             []string
	concurrencyFailed bool
	failed            bool
}

func newDeliveryStats(planned uint64) deliveryStats {
	return deliveryStats{
		planned:   planned,
		intervals: make(map[uint64]evidence.OverlapInterval),
	}
}
