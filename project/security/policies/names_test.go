package policies

import "testing"

func TestNames(t *testing.T) {
	if Names([]Policy{{Name: "p"}})[0] != "p" {
		t.Fatal("bad")
	}
}
