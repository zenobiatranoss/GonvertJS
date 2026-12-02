package parity

import "testing"

func TestPassed(t *testing.T) {
	got := Passed([]Result{{Passed: true}, {Passed: false}})
	if len(got) != 1 {
		t.Fatal(got)
	}
}
