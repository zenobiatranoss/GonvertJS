package hooks

import "testing"

func TestNames(t *testing.T) {
	if Names([]Hook{{Name: "h"}})[0] != "h" {
		t.Fatal("bad")
	}
}
