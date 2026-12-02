package diagnostics

import "testing"

func TestSeverities(t *testing.T) {
	if SeverityError == "" || SeverityWarning == "" || SeverityInfo == "" {
		t.Fatal("missing severity")
	}
}
