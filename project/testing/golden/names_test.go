package golden

import "testing"

func TestNames(t *testing.T) {
	if Names([]Case{{Name: "c"}})[0] != "c" {
		t.Fatal("bad")
	}
}
