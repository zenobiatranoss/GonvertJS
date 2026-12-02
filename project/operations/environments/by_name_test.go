package environments

import "testing"

func TestByName(t *testing.T) {
	e, ok := ByName([]Environment{{Name: "n"}}, "n")
	if !ok || e.Name != "n" {
		t.Fatalf("%#v %v", e, ok)
	}
}
