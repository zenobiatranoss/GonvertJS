package diagnostics

import "testing"

func TestCollectorHasErrors(t *testing.T) {
	var c Collector
	c.Add(Diagnostic{Severity: SeverityWarning})
	if c.HasErrors() {
		t.Fatal("no")
	}
	c.Add(Diagnostic{Severity: SeverityError})
	if !c.HasErrors() {
		t.Fatal("yes")
	}
}
