package diagnostics

import "testing"

func TestReportHasErrors(t *testing.T) {
	r := Report{Items: []Diagnostic{{Severity: SeverityWarning}}}
	if r.HasErrors() {
		t.Fatal("unexpected error")
	}
	r.Items = append(r.Items, Diagnostic{Severity: SeverityError})
	if !r.HasErrors() {
		t.Fatal("expected error")
	}
}
