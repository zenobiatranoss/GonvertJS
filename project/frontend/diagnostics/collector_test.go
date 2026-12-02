package diagnostics

import "testing"

func TestCollector(t *testing.T) {
	var c Collector
	c.Add(Diagnostic{Severity: SeverityWarning, Message: "w"})
	if len(c.List()) != 1 {
		t.Fatal("expected diagnostic")
	}
}
