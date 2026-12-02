package audits

import "testing"

func TestByStatus(t *testing.T) {
	got := ByStatus([]Audit{{Status: "open"}}, "open")
	if len(got) != 1 {
		t.Fatal(got)
	}
}
