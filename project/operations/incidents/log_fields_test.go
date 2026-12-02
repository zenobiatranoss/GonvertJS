package incidents

import "testing"

func TestLogFields(t *testing.T) {
	var l Log
	l.Add(Incident{ID: "1"})
	if l.List()[0].ID != "1" {
		t.Fatalf("%#v", l.List())
	}
}
