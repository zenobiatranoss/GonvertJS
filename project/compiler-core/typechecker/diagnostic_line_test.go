package typechecker

import "testing"

func TestDiagnosticLine(t *testing.T) {
	d := Diagnostic{Line: 4}
	if d.Line != 4 {
		t.Fatalf("%#v", d)
	}
}
