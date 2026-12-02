package emitters

import "testing"

func TestContextZero(t *testing.T) {
	var c Context
	if c.Indent != 0 {
		t.Fatalf("%#v", c)
	}
}
