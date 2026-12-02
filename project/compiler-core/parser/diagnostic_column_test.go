package parser

import "testing"

func TestDiagnosticColumn(t *testing.T) {
	d := Diagnostic{Column: 2}
	if d.Column != 2 {
		t.Fatalf("%#v", d)
	}
}
