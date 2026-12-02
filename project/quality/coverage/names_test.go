package coverage

import "testing"

func TestNames(t *testing.T) {
	if Names([]Report{{Name: "n"}})[0] != "n" {
		t.Fatal("bad")
	}
}
