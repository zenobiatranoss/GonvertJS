package generators

import "testing"

func TestContractHasOutput(t *testing.T) {
	if !(Contract{Output: "o"}).HasOutput() {
		t.Fatal("expected")
	}
}
