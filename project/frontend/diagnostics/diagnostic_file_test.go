package diagnostics

import "testing"

func TestDiagnosticFile(t *testing.T) {
	d := Diagnostic{File: "f"}
	if d.File != "f" {
		t.Fatalf("%#v", d)
	}
}
