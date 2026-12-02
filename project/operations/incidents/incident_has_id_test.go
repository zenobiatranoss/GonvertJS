package incidents

import "testing"

func TestIncidentHasID(t *testing.T) {
	if !(Incident{ID: "1"}).HasID() {
		t.Fatal("expected")
	}
}
