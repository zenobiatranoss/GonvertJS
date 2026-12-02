package emitters

import "testing"

func TestContextIndent(t *testing.T) {
	c := Context{Indent: 3}
	if c.Indent != 3 {
		t.Fatalf("%#v", c)
	}
}
