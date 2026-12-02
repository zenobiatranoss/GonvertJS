package diagnostics

import "testing"

func TestDiagnosticIsZero(t *testing.T) {
	if !(Diagnostic{}).IsZero() {
		t.Fatal("expected")
	}
}
