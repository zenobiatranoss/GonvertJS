package diagnostics

import "testing"

func TestCollectorCount(t *testing.T) {
	var c Collector
	c.Add(Diagnostic{})
	if c.Count() != 1 {
		t.Fatal(c.Count())
	}
}
