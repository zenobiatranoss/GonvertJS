package diagnostics

import "testing"

func TestCollectorLen(t *testing.T) {
	var c Collector
	c.Add(Diagnostic{})
	if len(c.List()) != 1 {
		t.Fatal("expected 1")
	}
}
