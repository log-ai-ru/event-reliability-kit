package version

import "testing"

func TestDefaultBinaryVersion(t *testing.T) {
	if Binary != Development {
		t.Fatalf("Binary = %q, want %q", Binary, Development)
	}
}
