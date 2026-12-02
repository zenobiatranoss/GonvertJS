package micro

import "testing"

func TestResult(t *testing.T) {
	r := Result{Name: "bench", NsPerOp: 10}
	if r.Name == "" {
		t.Fatalf("%#v", r)
	}
}
