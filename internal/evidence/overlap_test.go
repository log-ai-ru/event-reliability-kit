package evidence

import "testing"

func TestCalculateOverlap(t *testing.T) {
	tests := []struct {
		name      string
		intervals []overlapInterval
		minimum   uint64
		wantMax   uint64
		wantDur   uint64
		wantValid uint64
	}{
		{
			name: "continuous overlap across adjacent boundaries",
			intervals: []overlapInterval{
				{start: 0, end: 10},
				{start: 0, end: 5},
				{start: 5, end: 15},
			},
			minimum: 2, wantMax: 2, wantDur: 10, wantValid: 3,
		},
		{
			name: "touching intervals do not overlap",
			intervals: []overlapInterval{
				{start: 0, end: 5},
				{start: 5, end: 10},
			},
			minimum: 2, wantMax: 1, wantDur: 0, wantValid: 2,
		},
		{
			name: "disjoint qualifying periods use longest continuous duration",
			intervals: []overlapInterval{
				{start: 0, end: 4},
				{start: 0, end: 4},
				{start: 6, end: 15},
				{start: 6, end: 15},
			},
			minimum: 2, wantMax: 2, wantDur: 9, wantValid: 4,
		},
		{
			name: "zero length intervals are ignored",
			intervals: []overlapInterval{
				{start: 1, end: 1},
				{start: 0, end: 5},
				{start: 0, end: 5},
			},
			minimum: 2, wantMax: 2, wantDur: 5, wantValid: 2,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := calculateOverlap(tt.intervals, tt.minimum)
			if err != nil {
				t.Fatal(err)
			}
			if got.maxSimultaneous != tt.wantMax ||
				got.qualifyingNS != tt.wantDur ||
				got.validIntervals != tt.wantValid {
				t.Fatalf("got %+v; want max=%d duration=%d valid=%d",
					got, tt.wantMax, tt.wantDur, tt.wantValid)
			}
		})
	}
}

func TestCalculateOverlapRejectsInvalidInput(t *testing.T) {
	if _, err := calculateOverlap(nil, 1); err == nil {
		t.Fatal("expected invalid minimum to be rejected")
	}

	if _, err := calculateOverlap([]overlapInterval{
		{start: 10, end: 5},
	}, 2); err == nil {
		t.Fatal("expected reversed interval to be rejected")
	}
}
