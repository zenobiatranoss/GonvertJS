package contracts

import "testing"

func TestContractHasNameVersion(t *testing.T) {
	if !(Contract{Name: "n", Version: "v"}).HasNameVersion() {
		t.Fatal("expected")
	}
}
