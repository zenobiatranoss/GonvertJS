package incidents

import "testing"

func TestIncidentHasSeverity(t *testing.T) {
	if !(Incident{Severity: "high"}).HasSeverity() {
		t.Fatal("expected")
	}
}
