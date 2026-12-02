package tutorials

import "testing"

func TestTutorial(t *testing.T) {
	t2 := Tutorial{Title: "t", Level: "beginner", Path: "p"}
	if t2.Level != "beginner" {
		t.Fatalf("%#v", t2)
	}
}
