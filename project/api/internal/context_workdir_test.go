package internal

import "testing"

func TestContextWorkdir(t *testing.T) {
	c := Context{WorkDir: "/w"}
	if c.WorkDir != "/w" {
		t.Fatalf("%#v", c)
	}
}
