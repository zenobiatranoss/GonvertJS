package micro

import "testing"

func TestResultNs(t *testing.T) {
	r := Result{NsPerOp: 5}
	if r.NsPerOp != 5 {
		t.Fatalf("%#v", r)
	}
}
