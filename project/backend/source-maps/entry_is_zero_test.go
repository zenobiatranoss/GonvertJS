package sourcemaps

import "testing"

func TestEntryIsZero(t *testing.T) {
	if !(Entry{}).IsZero() {
		t.Fatal("expected")
	}
}
