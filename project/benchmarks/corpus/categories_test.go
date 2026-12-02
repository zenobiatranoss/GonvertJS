package corpus

import "testing"

func TestCategories(t *testing.T) {
	got := Categories([]Case{{Category: "a"}, {Category: "a"}, {Category: "b"}})
	if len(got) != 2 {
		t.Fatalf("%#v", got)
	}
}
