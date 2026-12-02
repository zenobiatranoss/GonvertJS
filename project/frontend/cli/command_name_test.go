package cli

import "testing"

func TestCommandName(t *testing.T) {
	c := Command{Name: "n"}
	if c.Name != "n" {
		t.Fatalf("%#v", c)
	}
}
