package typechecker

import "testing"

func TestDiagnosticHasLine(t *testing.T) {
	if !(Diagnostic{Line: 1}).HasLine() {
		t.Fatal("expected")
	}
}
