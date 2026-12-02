package incidents

import "testing"

func TestLogClear(t *testing.T) {
	var l Log
	l.Add(Incident{})
	l.Clear()
	if l.Count() != 0 {
		t.Fatal(l.Count())
	}
}
