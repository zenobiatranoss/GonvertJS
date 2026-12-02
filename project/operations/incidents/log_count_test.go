package incidents

import "testing"

func TestLogCount(t *testing.T) {
	var l Log
	l.Add(Incident{})
	if l.Count() != 1 {
		t.Fatal(l.Count())
	}
}
