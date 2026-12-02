package advanced

import "testing"

func TestByName(t *testing.T) {
	e, ok := ByName([]Example{{Name: "e"}}, "e")
	if !ok || e.Name != "e" {
		t.Fatalf("%#v %v", e, ok)
	}
}
