package diagnostics

import "testing"

func TestDiagnosticFields(t *testing.T) {
	d := Diagnostic{Severity: SeverityInfo, Code: "I1", Message: "m"}
	if d.Code != "I1" {
		t.Fatalf("%#v", d)
	}
}
