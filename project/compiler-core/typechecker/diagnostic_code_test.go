package typechecker

import "testing"

func TestDiagnosticCode(t *testing.T) {
	d := Diagnostic{Code: "E"}
	if d.Code != "E" {
		t.Fatalf("%#v", d)
	}
}
