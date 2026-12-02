package diagnostics

import "testing"

func TestDiagnosticHasMessage(t *testing.T) {
	if !(Diagnostic{Message: "m"}).HasMessage() {
		t.Fatal("expected")
	}
}
