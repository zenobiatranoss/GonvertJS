package incidents

import "testing"

func TestIncidentID(t *testing.T) {
	i := Incident{ID: "i"}
	if i.ID != "i" {
		t.Fatalf("%#v", i)
	}
}
