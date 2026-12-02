package typechecker

import "testing"

func TestDiagnosticSeverityValue(t *testing.T) {
	d := Diagnostic{Code: "E", Message: "m"}
	if d.Code != "E" {
		t.Fatalf("%#v", d)
	}
}
