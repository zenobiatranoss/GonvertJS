package diagnostics

import "testing"

func TestCollectorEmpty(t *testing.T) {
	var c Collector
	if len(c.List()) != 0 {
		t.Fatal("expected empty")
	}
}
