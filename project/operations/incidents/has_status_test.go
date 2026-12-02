package incidents

import "testing"

func TestHasStatus(t *testing.T) {
	var l Log
	l.Add(Incident{Status: "open"})
	if !l.HasStatus("open") {
		t.Fatal("expected")
	}
}
