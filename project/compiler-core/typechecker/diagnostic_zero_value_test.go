package typechecker

import "testing"

func TestDiagnosticZero(t *testing.T) {
	if !(Diagnostic{}).Zero() {
		t.Fatal("expected")
	}
}
