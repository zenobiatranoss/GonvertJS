package typechecker

import "testing"

func TestDiagnosticHasCode(t *testing.T) {
	if !(Diagnostic{Code: "C"}).HasCode() {
		t.Fatal("expected")
	}
}
