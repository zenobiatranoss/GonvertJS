package generators

import "testing"

func TestContractInput(t *testing.T) {
	c := Contract{Input: "i"}
	if c.Input != "i" {
		t.Fatalf("%#v", c)
	}
}
