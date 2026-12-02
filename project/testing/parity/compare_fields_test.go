package parity

import "testing"

func TestCompareResultFields(t *testing.T) {
	c := CompareResult{Case: Case{Name: "n"}, Result: Result{Name: "n", Passed: false}}
	if c.Result.Passed {
		t.Fatalf("%#v", c)
	}
}
