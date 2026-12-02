package changelog

import "testing"

func TestEntryVersion(t *testing.T) {
	e := Entry{Version: "1"}
	if e.Version != "1" {
		t.Fatalf("%#v", e)
	}
}
