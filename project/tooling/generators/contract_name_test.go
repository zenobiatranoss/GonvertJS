package generators

import "testing"

func TestContractName(t *testing.T) {
	c := Contract{Name: "n"}
	if c.Name != "n" {
		t.Fatalf("%#v", c)
	}
}
