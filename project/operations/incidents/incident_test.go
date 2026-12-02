package incidents

import "testing"

func TestIncident(t *testing.T) {
	i := Incident{ID: "I1", Title: "t", Severity: string(SeverityHigh), Status: "open"}
	if i.ID == "" {
		t.Fatalf("%#v", i)
	}
}
