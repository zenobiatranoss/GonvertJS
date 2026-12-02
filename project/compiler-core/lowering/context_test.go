package lowering

import "testing"

func TestContextNextTemp(t *testing.T) {
	var c Context
	a := c.NextTemp("tmp")
	b := c.NextTemp("tmp")
	if a == "" || b == "" || a == b {
		t.Fatalf("unexpected temps %q %q", a, b)
	}
	if c.TempCounter != 2 {
		t.Fatalf("counter=%d", c.TempCounter)
	}
}
