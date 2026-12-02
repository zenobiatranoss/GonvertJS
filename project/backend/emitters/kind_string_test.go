package emitters

import "testing"

func TestKindString(t *testing.T) {
	if KindString("x") != "x" {
		t.Fatal("bad")
	}
}
