package cli

import "testing"

func TestCommandFields(t *testing.T) {
	c := Command{Name: "n", Description: "d"}
	if c.Description != "d" {
		t.Fatalf("%#v", c)
	}
}
