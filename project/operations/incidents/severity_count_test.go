package incidents

import "testing"

func TestSeverityCount(t *testing.T) {
	var l Log
	l.Add(Incident{Severity: "high"})
	if l.SeverityCount("high") != 1 {
		t.Fatal("bad")
	}
}
