package incidents

import "testing"

func TestCountOpen(t *testing.T) {
	var l Log
	l.Add(Incident{Status: "open"})
	l.Add(Incident{Status: "resolved"})
	if l.CountOpen() != 1 {
		t.Fatal(l.CountOpen())
	}
}
