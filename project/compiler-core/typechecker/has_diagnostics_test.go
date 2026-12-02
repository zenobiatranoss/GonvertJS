package typechecker

import "testing"

func TestHasDiagnostics(t *testing.T) {
	if !HasDiagnostics([]Diagnostic{{}}) {
		t.Fatal("expected")
	}
}
