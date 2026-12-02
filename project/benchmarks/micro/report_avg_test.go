package micro

import "testing"

func TestAverageNsPerOp(t *testing.T) {
	r := Report{Results: []Result{{NsPerOp: 10}, {NsPerOp: 20}}}
	if r.AverageNsPerOp() != 15 {
		t.Fatal(r.AverageNsPerOp())
	}
}
