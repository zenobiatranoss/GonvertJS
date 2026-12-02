package diagnostics

import "testing"

func TestMessages(t *testing.T) {
	var c Collector
	c.Add(Diagnostic{Message: "m"})
	if c.Messages()[0] != "m" {
		t.Fatal("bad")
	}
}
