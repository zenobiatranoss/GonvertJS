package incidents

import "testing"

func TestLogOpen(t *testing.T) {
	var l Log
	l.Add(Incident{Status: "open"})
	l.Add(Incident{Status: "resolved"})
	if len(l.Open()) != 1 {
		t.Fatal(l.Open())
	}
}
