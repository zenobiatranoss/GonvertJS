package parity

import "testing"

func TestCompareResult(t *testing.T) {
	r := CompareResult{Case: Case{Name: "x"}, Result: Result{Name: "x", Passed: true}}
	if !r.Result.Passed || r.Case.Name != "x" {
		t.Fatalf("unexpected: %#v", r)
	}
}
