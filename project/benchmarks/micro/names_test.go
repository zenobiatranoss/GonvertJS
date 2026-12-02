package micro

import "testing"

func TestNames(t *testing.T) {
	if Names([]Case{{Name: "a"}})[0] != "a" {
		t.Fatal("bad")
	}
}
