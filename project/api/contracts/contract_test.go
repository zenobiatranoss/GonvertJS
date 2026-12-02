package contracts

import "testing"

func TestContract(t *testing.T) {
	c := Contract{Name: "n", Version: "1", Description: "d"}
	if c.Version != "1" {
		t.Fatalf("%#v", c)
	}
}
