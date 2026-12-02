package maintenance

import "testing"

func TestNames(t *testing.T) {
	if Names([]Task{{Name: "t"}})[0] != "t" {
		t.Fatal("bad")
	}
}
