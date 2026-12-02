package incidents

import "testing"

func TestIncidentStatus(t *testing.T) {
	i := Incident{Status: "open"}
	if i.Status != "open" {
		t.Fatalf("%#v", i)
	}
}
