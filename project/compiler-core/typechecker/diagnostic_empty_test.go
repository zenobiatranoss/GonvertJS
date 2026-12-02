package typechecker

import "testing"

func TestDiagnosticIsEmpty(t *testing.T) {
	if !(Diagnostic{}).IsEmpty() {
		t.Fatal("expected")
	}
}
