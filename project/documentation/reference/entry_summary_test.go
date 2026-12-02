package reference

import "testing"

func TestEntrySummary(t *testing.T) {
	e := Entry{Summary: "s"}
	if e.Summary != "s" {
		t.Fatalf("%#v", e)
	}
}
