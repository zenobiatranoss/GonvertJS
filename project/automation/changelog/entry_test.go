package changelog

import "testing"

func TestEntry(t *testing.T) {
	e := Entry{Version: "1.0.0", Summary: "init"}
	if e.Version == "" {
		t.Fatalf("%#v", e)
	}
}
