package contracts

import "testing"

func TestContractDesc(t *testing.T) {
	c := Contract{Description: "d"}
	if c.Description != "d" {
		t.Fatalf("%#v", c)
	}
}
