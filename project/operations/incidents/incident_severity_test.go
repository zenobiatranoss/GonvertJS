package incidents

import "testing"

func TestIncidentSeverity(t *testing.T) {
	i := Incident{Severity: "high"}
	if i.Severity != "high" {
		t.Fatalf("%#v", i)
	}
}
