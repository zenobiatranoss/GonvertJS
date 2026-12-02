package emitters

import "testing"

func TestContextWithIndent(t *testing.T) {
	c := Context{}.WithIndent(2)
	if c.Indent != 2 {
		t.Fatal(c.Indent)
	}
}
