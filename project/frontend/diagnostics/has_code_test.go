package diagnostics

import "testing"

func TestHasCode(t *testing.T) {
	var c Collector
	c.Add(Diagnostic{Code: "C"})
	if !c.HasCode("C") {
		t.Fatal("expected")
	}
}
