package guides

import "testing"

func TestGuide(t *testing.T) {
	g := Guide{Title: "T", Path: "p", Topic: "t"}
	if g.Title == "" {
		t.Fatalf("%#v", g)
	}
}
