package diagnostics

import "testing"

func TestDiagnosticHasFile(t *testing.T) {
	if !(Diagnostic{File: "f"}).HasFile() {
		t.Fatal("expected")
	}
}
