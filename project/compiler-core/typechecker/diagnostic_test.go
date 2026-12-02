package typechecker

import "testing"

func TestDiagnostic(t *testing.T) {
	d := Diagnostic{File: "a.go", Line: 1, Column: 2, Code: "T1", Message: "bad"}
	if d.Code != "T1" {
		t.Fatalf("unexpected: %#v", d)
	}
}
