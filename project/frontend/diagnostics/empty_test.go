package diagnostics

import "testing"

func TestEmpty(t *testing.T) {
	var c Collector
	if !c.Empty() {
		t.Fatal("expected")
	}
}
