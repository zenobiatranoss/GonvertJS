package incidents

import "testing"

func TestBySeverity(t *testing.T) {
	var l Log
	l.Add(Incident{Severity: "high"})
	if len(l.BySeverity("high")) != 1 {
		t.Fatal("bad")
	}
}
