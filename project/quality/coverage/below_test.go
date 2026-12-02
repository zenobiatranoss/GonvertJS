package coverage

import "testing"

func TestBelow(t *testing.T) {
	got := Below([]Report{{Percent: 10}, {Percent: 90}}, 50)
	if len(got) != 1 {
		t.Fatal(got)
	}
}
