package diagnostics

import "testing"

func TestCollectorHas(t *testing.T) {
	var c Collector
	if c.Has() {
		t.Fatal("empty")
	}
	c.Add(Diagnostic{})
	if !c.Has() {
		t.Fatal("expected")
	}
}
