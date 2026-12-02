package ci

import "testing"

func TestRequiredGates(t *testing.T) {
	got := RequiredGates([]Gate{{Required: true}, {Required: false}})
	if len(got) != 1 {
		t.Fatal(got)
	}
}
