package generators

import "testing"

func TestContractNames(t *testing.T) {
	if ContractNames([]Contract{{Name: "c"}})[0] != "c" {
		t.Fatal("bad")
	}
}
