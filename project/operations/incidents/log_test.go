package incidents

import "testing"

func TestLog(t *testing.T) {
	var l Log
	l.Add(Incident{ID: "I1", Title: "outage", Severity: "high", Status: "open"})
	if len(l.List()) != 1 {
		t.Fatal("expected incident")
	}
}
