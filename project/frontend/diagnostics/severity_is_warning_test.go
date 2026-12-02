package diagnostics

import "testing"

func TestSeverityIsWarning(t *testing.T) {
	if !SeverityWarning.IsWarning() {
		t.Fatal("expected")
	}
}
