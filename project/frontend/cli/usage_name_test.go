package cli

import "testing"

func TestUsageName(t *testing.T) {
	if Usage(Command{Name: "x", Description: "y"}) != "x - y" {
		t.Fatal("bad")
	}
}
