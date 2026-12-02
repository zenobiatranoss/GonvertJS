package maintenance

import "testing"

func TestByOwner(t *testing.T) {
	got := ByOwner([]Task{{Owner: "o"}}, "o")
	if len(got) != 1 {
		t.Fatal(got)
	}
}
