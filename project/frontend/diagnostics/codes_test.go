package diagnostics

import "testing"

func TestCodes(t *testing.T) {
	var c Collector
	c.Add(Diagnostic{Code: "C"})
	if c.Codes()[0] != "C" {
		t.Fatal("bad")
	}
}
