package internal

import "testing"

func TestContext(t *testing.T) {
	c := Context{WorkDir: "/tmp"}
	if c.WorkDir != "/tmp" {
		t.Fatalf("unexpected: %#v", c)
	}
}
