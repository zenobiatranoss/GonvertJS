package hooks

import "testing"

func TestEvents(t *testing.T) {
	if Events([]Hook{{Event: "e"}})[0] != "e" {
		t.Fatal("bad")
	}
}
