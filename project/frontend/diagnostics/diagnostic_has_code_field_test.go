package diagnostics

import "testing"

func TestDiagnosticHasCodeField(t *testing.T) {
	if !(Diagnostic{Code: "C"}).HasCodeField() {
		t.Fatal("expected")
	}
}
