package generators

import "testing"

func TestContractIsZero(t *testing.T) {
	if !(Contract{}).IsZero() {
		t.Fatal("expected")
	}
}
