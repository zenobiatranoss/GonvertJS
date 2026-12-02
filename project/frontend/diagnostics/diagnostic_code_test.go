package diagnostics

import "testing"

func TestDiagnosticCode(t *testing.T) {
	d := Diagnostic{Code: "C"}
	if d.Code != "C" {
		t.Fatalf("%#v", d)
	}
}
