package reference

import "testing"

func TestEntry(t *testing.T) {
	e := Entry{Name: "CLI", Path: "cli.md", Summary: "cli"}
	if e.Name != "CLI" {
		t.Fatalf("%#v", e)
	}
}
