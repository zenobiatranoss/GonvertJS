package parity

import "testing"

func TestFailed(t *testing.T) {
	got := Failed([]Result{{Passed: true}, {Passed: false}})
	if len(got) != 1 {
		t.Fatal(got)
	}
}
