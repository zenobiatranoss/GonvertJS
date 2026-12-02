package diagnostics

import "testing"

func TestMessagesByCode(t *testing.T) {
	var c Collector
	c.Add(Diagnostic{Code: "C", Message: "m"})
	if len(c.MessagesByCode("C")) != 1 {
		t.Fatal("bad")
	}
}
