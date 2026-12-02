package tutorials

import "testing"

func TestByLevel(t *testing.T) {
	got := ByLevel([]Tutorial{{Level: "beginner"}}, "beginner")
	if len(got) != 1 {
		t.Fatal(got)
	}
}
