package evidence

import (
	"errors"
)

type Snapshot struct {
	events         []EvidenceEvent
	canonicalJSON  []byte
	evidenceDigest string
}

func newSnapshot(
	events []EvidenceEvent,
	canonicalJSON []byte,
	evidenceDigest string,
) (Snapshot, error) {
	if len(events) == 0 {
		return Snapshot{}, errors.New("snapshot must contain evidence events")
	}
	if len(canonicalJSON) == 0 {
		return Snapshot{}, errors.New("canonical evidence JSON is required")
	}
	if evidenceDigest == "" {
		return Snapshot{}, errors.New("evidence digest is required")
	}

	ownedEvents := make([]EvidenceEvent, len(events))
	copy(ownedEvents, events)

	ownedJSON := make([]byte, len(canonicalJSON))
	copy(ownedJSON, canonicalJSON)

	return Snapshot{
		events:         ownedEvents,
		canonicalJSON:  ownedJSON,
		evidenceDigest: evidenceDigest,
	}, nil
}

func (s Snapshot) Events() []EvidenceEvent {
	events := make([]EvidenceEvent, len(s.events))
	copy(events, s.events)
	return events
}

func (s Snapshot) CanonicalJSON() []byte {
	data := make([]byte, len(s.canonicalJSON))
	copy(data, s.canonicalJSON)
	return data
}

func (s Snapshot) EvidenceDigest() string {
	return s.evidenceDigest
}
