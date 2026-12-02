package decisions

import "testing"

func TestByStatus(t *testing.T) {
	got := ByStatus([]Record{{Status: StatusAccepted}, {Status: StatusProposed}}, StatusAccepted)
	if len(got) != 1 {
		t.Fatal(got)
	}
}
