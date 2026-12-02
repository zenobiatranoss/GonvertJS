package contracts

import "testing"

func TestNames(t *testing.T) {
	if Names([]Contract{{Name: "c"}})[0] != "c" {
		t.Fatal("bad")
	}
}
