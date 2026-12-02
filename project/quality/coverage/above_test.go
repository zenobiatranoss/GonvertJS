package coverage

import "testing"

func TestAbove(t *testing.T) {
	got := Above([]Report{{Percent: 10}, {Percent: 90}}, 50)
	if len(got) != 1 {
		t.Fatal(got)
	}
}
