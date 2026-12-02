package diagnostics

import "testing"

func TestAllSeverities(t *testing.T) {
	if len(AllSeverities()) != 3 {
		t.Fatal("expected 3 severities")
	}
}
