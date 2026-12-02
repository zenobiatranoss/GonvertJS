package typechecker

import "testing"

func TestDiagnosticError(t *testing.T) {
	d := Diagnostic{File: "a.go", Line: 1, Column: 2, Message: "bad"}
	if d.Error() != "a.go:1:2: bad" {
		t.Fatalf("got %q", d.Error())
	}
}
