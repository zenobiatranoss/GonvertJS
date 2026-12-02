package generators

import "testing"

func TestContractHasName(t *testing.T) {
	if !(Contract{Name: "n"}).HasName() {
		t.Fatal("expected")
	}
}
