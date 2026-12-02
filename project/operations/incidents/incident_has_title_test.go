package incidents

import "testing"

func TestIncidentHasTitle(t *testing.T) {
	if !(Incident{Title: "t"}).HasTitle() {
		t.Fatal("expected")
	}
}
