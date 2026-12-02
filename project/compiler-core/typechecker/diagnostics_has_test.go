package typechecker

import "testing"

func TestCheckResultHasDiagnostics(t *testing.T) {
	r := CheckResult{Diagnostics: []Diagnostic{{}}}
	if !r.HasDiagnostics() {
		t.Fatal("expected true")
	}
}
