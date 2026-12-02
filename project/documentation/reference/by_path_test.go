package reference

import "testing"

func TestByPath(t *testing.T) {
	e, ok := ByPath([]Entry{{Path: "p"}}, "p")
	if !ok || e.Path != "p" {
		t.Fatalf("%#v %v", e, ok)
	}
}
