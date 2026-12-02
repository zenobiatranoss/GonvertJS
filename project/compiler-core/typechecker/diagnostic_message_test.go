package typechecker

import "testing"

func TestDiagnosticMessage(t *testing.T) {
	d := Diagnostic{Message: "m"}
	if d.Message != "m" {
		t.Fatalf("%#v", d)
	}
}
