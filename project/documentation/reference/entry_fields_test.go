package reference

import "testing"

func TestEntryFields(t *testing.T) {
	e := Entry{Name: "n", Path: "p", Summary: "s"}
	if e.Summary != "s" {
		t.Fatalf("%#v", e)
	}
}
