package shims

import "testing"

func TestCoverage(t *testing.T) {
	c := Coverage{Package: "fmt", Total: 10, Shimmed: 7}
	if c.Package != "fmt" || c.Shimmed > c.Total {
		t.Fatalf("unexpected: %#v", c)
	}
}
