package contracts

import "testing"

func TestContractHasVersion(t *testing.T) {
	if !(Contract{Version: "v1"}).HasVersion() {
		t.Fatal("expected")
	}
}
