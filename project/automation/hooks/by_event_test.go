package hooks

import "testing"

func TestByEvent(t *testing.T) {
	got := ByEvent([]Hook{{Event: "pre"}}, "pre")
	if len(got) != 1 {
		t.Fatal(got)
	}
}
