package incidents

import "testing"

func TestByStatus(t *testing.T) {
	var l Log
	l.Add(Incident{Status: "open"})
	if len(l.ByStatus("open")) != 1 {
		t.Fatal("bad")
	}
}
