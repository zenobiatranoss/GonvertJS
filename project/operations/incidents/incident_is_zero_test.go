package incidents

import "testing"

func TestIncidentIsZero(t *testing.T) {
	if !(Incident{}).IsZero() {
		t.Fatal("expected")
	}
}
