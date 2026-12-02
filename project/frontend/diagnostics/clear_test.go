package diagnostics

import "testing"

func TestClear(t *testing.T) {
	var c Collector
	c.Add(Diagnostic{})
	c.Clear()
	if c.Count() != 0 {
		t.Fatal(c.Count())
	}
}
