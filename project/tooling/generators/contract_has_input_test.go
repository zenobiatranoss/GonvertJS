package generators

import "testing"

func TestContractHasInput(t *testing.T) {
	if !(Contract{Input: "i"}).HasInput() {
		t.Fatal("expected")
	}
}
