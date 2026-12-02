package cli

import "testing"

func TestCommand(t *testing.T) {
	c := Command{Name: "go2js", Description: "compile"}
	if c.Name == "" || c.Description == "" {
		t.Fatalf("unexpected: %#v", c)
	}
}
