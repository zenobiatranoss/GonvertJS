package corpus

import "testing"

func TestByCategory(t *testing.T) {
	got := ByCategory([]Case{{Category: "a"}, {Category: "b"}}, "a")
	if len(got) != 1 {
		t.Fatal(got)
	}
}
