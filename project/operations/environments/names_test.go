package environments

import "testing"

func TestNames(t *testing.T) {
	if Names([]Environment{{Name: "n"}})[0] != "n" {
		t.Fatal("bad")
	}
}
