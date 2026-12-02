package changelog

import "testing"

func TestEntryHasVersion(t *testing.T) {
	if !(Entry{Version: "v1"}).HasVersion() {
		t.Fatal("expected")
	}
}
