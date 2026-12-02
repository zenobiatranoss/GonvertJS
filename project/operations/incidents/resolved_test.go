package incidents

import "testing"

func TestResolved(t *testing.T) {
	var l Log
	l.Add(Incident{Status: "resolved"})
	if len(l.Resolved()) != 1 {
		t.Fatal("bad")
	}
}
