package generators

import "testing"

func TestContractOutput(t *testing.T) {
	c := Contract{Output: "o"}
	if c.Output != "o" {
		t.Fatalf("%#v", c)
	}
}
