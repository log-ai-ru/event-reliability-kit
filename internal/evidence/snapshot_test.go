package evidence

import (
	"bytes"
	"testing"
	"time"
)

func TestSnapshotDefensiveCopies(t *testing.T) {
	origin := time.Now().UTC()
	payload := NewScenarioStartedPayload()

	event, err := newEvidenceEvent(
		1,
		origin,
		0,
		EnvelopeContext{},
		payload,
	)
	if err != nil {
		t.Fatal(err)
	}

	originalJSON := []byte(`{"events":[]}`)
	events := []EvidenceEvent{event}

	snapshot, err := newSnapshot(events, originalJSON, "test-digest")
	if err != nil {
		t.Fatal(err)
	}

	events[0] = EvidenceEvent{}
	originalJSON[0] = 'X'

	gotEvents := snapshot.Events()
	if len(gotEvents) != 1 || gotEvents[0].Sequence() != 1 {
		t.Fatal("snapshot events changed through constructor inputs")
	}

	gotEvents[0] = EvidenceEvent{}
	if snapshot.Events()[0].Sequence() != 1 {
		t.Fatal("snapshot events changed through accessor")
	}

	gotJSON := snapshot.CanonicalJSON()
	if !bytes.Equal(gotJSON, []byte(`{"events":[]}`)) {
		t.Fatalf("snapshot JSON changed through constructor input: %s", gotJSON)
	}

	gotJSON[0] = 'X'
	if !bytes.Equal(snapshot.CanonicalJSON(), []byte(`{"events":[]}`)) {
		t.Fatal("snapshot JSON changed through accessor")
	}

	if snapshot.EvidenceDigest() != "test-digest" {
		t.Fatal("snapshot digest changed")
	}
}
