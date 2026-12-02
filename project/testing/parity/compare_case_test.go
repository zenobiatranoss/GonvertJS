package parity

import "testing"

func TestCompareResultCase(t *testing.T) {
	c := CompareResult{Case: Case{Name: "n"}}
	if c.Case.Name != "n" {
		t.Fatalf("%#v", c)
	}
}
