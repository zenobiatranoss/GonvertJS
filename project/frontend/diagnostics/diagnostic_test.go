package diagnostics

import "testing"

func TestFormat(t *testing.T) {
	d := Diagnostic{Severity: SeverityError, Message: "boom", File: "f.go", Line: 1, Column: 2}
	got := Format(d)
	want := "f.go:1:2: error: boom"
	if got != want {
		t.Fatalf("got %q want %q", got, want)
	}
}
