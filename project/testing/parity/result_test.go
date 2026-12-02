package parity

import "testing"

func TestResult(t *testing.T) {
	r := Result{Name: "case", Passed: true}
	if !r.Passed {
		t.Fatalf("unexpected: %#v", r)
	}
}
