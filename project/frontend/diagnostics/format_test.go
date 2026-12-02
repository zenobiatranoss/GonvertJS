package diagnostics

import "testing"

func TestFormatNoFile(t *testing.T) {
	d := Diagnostic{Severity: SeverityError, Message: "boom"}
	if Format(d) != "error: boom" {
		t.Fatalf("%q", Format(d))
	}
}
