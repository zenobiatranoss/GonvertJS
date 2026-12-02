package releasenotes

import "testing"

func TestNoteSummary(t *testing.T) {
	n := Note{Summary: "s"}
	if n.Summary != "s" {
		t.Fatalf("%#v", n)
	}
}
