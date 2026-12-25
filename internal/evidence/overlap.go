package evidence

import (
	"errors"
	"sort"
)

type overlapInterval struct {
	start uint64
	end   uint64
}

type overlapPoint struct {
	at    uint64
	start bool
}

type overlapResult struct {
	maxSimultaneous uint64
	qualifyingNS    uint64
	validIntervals  uint64
}

func calculateOverlap(
	intervals []overlapInterval,
	minAttempts uint64,
) (overlapResult, error) {
	if minAttempts < 2 {
		return overlapResult{}, errors.New("minimum overlap attempts must be at least two")
	}

	points := make([]overlapPoint, 0, len(intervals)*2)
	var result overlapResult

	for _, interval := range intervals {
		if interval.end < interval.start {
			return overlapResult{}, errors.New("overlap interval end precedes start")
		}
		if interval.end == interval.start {
			continue
		}

		result.validIntervals++
		points = append(points,
			overlapPoint{at: interval.start, start: true},
			overlapPoint{at: interval.end, start: false},
		)
	}

	sort.Slice(points, func(i, j int) bool {
		if points[i].at != points[j].at {
			return points[i].at < points[j].at
		}
		return !points[i].start && points[j].start
	})

	var active uint64
	var qualifyingStart uint64
	var qualifying bool

	for i := 0; i < len(points); {
		at := points[i].at

		for i < len(points) && points[i].at == at && !points[i].start {
			if active == 0 {
				return overlapResult{}, errors.New("invalid overlap interval sweep")
			}
			active--
			i++
		}

		for i < len(points) && points[i].at == at && points[i].start {
			active++
			i++
		}

		if active > result.maxSimultaneous {
			result.maxSimultaneous = active
		}

		if active >= minAttempts {
			if !qualifying {
				qualifyingStart = at
				qualifying = true
			}
		} else if qualifying {
			duration := at - qualifyingStart
			if duration > result.qualifyingNS {
				result.qualifyingNS = duration
			}
			qualifying = false
		}
	}

	return result, nil
}
