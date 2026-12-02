package profiles

import "testing"

func TestNames(t *testing.T) {
	if Names([]Profile{{Name: "p"}})[0] != "p" {
		t.Fatal("bad")
	}
}
