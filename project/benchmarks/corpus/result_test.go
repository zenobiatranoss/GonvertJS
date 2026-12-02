package corpus

import "testing"

func TestResult(t *testing.T) {
	r := Result{Name: "case", Passed: true, DurationMS: 10}
	if !r.Passed || r.DurationMS != 10 {
		t.Fatalf("unexpected: %#v", r)
	}
}
