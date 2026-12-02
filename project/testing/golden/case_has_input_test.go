package golden

import "testing"

func TestCaseHasInput(t *testing.T) {
	if !(Case{Input: "i"}).HasInput() {
		t.Fatal("expected")
	}
}
