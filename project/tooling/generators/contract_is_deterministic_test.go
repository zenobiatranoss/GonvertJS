package generators

import "testing"

func TestContractIsDeterministic(t *testing.T) {
	if !(Contract{Deterministic: true}).IsDeterministic() {
		t.Fatal("expected")
	}
}
