package changelog

import "testing"

func TestEntryHasVersionSummary(t *testing.T) {
	if !(Entry{Version: "v", Summary: "s"}).HasVersionSummary() {
		t.Fatal("expected")
	}
}
