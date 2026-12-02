package reference

import "testing"

func TestSummaries(t *testing.T) {
	if Summaries([]Entry{{Summary: "s"}})[0] != "s" {
		t.Fatal("bad")
	}
}
