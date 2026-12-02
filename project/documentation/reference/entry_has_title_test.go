package reference

import "testing"

func TestEntryHasSummary(t *testing.T) {
	if !(Entry{Summary: "s"}).HasSummary() {
		t.Fatal("expected")
	}
}
