package support

import "testing"

func TestByChannel(t *testing.T) {
	got := ByChannel([]Request{{Channel: "c"}}, "c")
	if len(got) != 1 {
		t.Fatal(got)
	}
}
