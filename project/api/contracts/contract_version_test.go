package contracts

import "testing"

func TestContractVersion(t *testing.T) {
	c := Contract{Version: "v"}
	if c.Version != "v" {
		t.Fatalf("%#v", c)
	}
}
