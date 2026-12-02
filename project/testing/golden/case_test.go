package golden

import "testing"

func TestCase(t *testing.T) {
	c := Case{Name: "x", Input: "in", Expected: "out"}
	if c.Name != "x" || c.Expected != "out" {
		t.Fatalf("unexpected: %#v", c)
	}
}
