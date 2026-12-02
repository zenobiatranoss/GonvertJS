package releasenotes

import "testing"

func TestSummaries(t *testing.T) {
	if Summaries([]Note{{Summary: "s"}})[0] != "s" {
		t.Fatal("bad")
	}
}
