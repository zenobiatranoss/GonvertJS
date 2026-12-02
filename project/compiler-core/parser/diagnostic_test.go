package parser

import "testing"

func TestDiagnostic(t *testing.T) {
	d := Diagnostic{File: "a.go", Line: 1, Column: 2, Severity: SeverityError, Message: "bad"}
	if d.Severity != SeverityError {
		t.Fatalf("unexpected: %#v", d)
	}
}
