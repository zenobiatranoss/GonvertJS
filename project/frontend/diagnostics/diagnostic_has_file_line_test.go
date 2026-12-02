package diagnostics

import "testing"

func TestDiagnosticHasFileLine(t *testing.T) {
	if !(Diagnostic{File: "f", Line: 1}).HasFileLine() {
		t.Fatal("expected")
	}
}
