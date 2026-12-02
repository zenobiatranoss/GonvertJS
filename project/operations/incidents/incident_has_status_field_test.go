package incidents

import "testing"

func TestIncidentHasStatusField(t *testing.T) {
	if !(Incident{Status: "open"}).HasStatusField() {
		t.Fatal("expected")
	}
}
