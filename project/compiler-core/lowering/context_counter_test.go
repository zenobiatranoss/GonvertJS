package lowering

import "testing"

func TestContextCounter(t *testing.T) {
	c := Context{}
	c.NextTemp("x")
	if c.TempCounter != 1 {
		t.Fatalf("%d", c.TempCounter)
	}
}
