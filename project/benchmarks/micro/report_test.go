package micro

import "testing"

func TestReport(t *testing.T) {
	r := Report{Results: []Result{{Name: "x"}}}
	if r.Count() != 1 {
		t.Fatalf("got %d", r.Count())
	}
}
