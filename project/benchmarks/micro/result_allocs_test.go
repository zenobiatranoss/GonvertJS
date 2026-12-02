package micro

import "testing"

func TestResultAllocs(t *testing.T) {
	r := Result{AllocsPerOp: 2}
	if r.AllocsPerOp != 2 {
		t.Fatalf("%#v", r)
	}
}
