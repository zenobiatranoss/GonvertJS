package incidents

import "testing"

func TestIncidentFields(t *testing.T) {
	i := Incident{ID: "1", Title: "t", Severity: "h", Status: "s"}
	if i.Status != "s" {
		t.Fatalf("%#v", i)
	}
}
