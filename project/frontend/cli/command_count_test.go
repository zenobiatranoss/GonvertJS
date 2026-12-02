package cli

import "testing"

func TestCommandCount(t *testing.T) {
	if CommandCount([]Command{{}}) != 1 {
		t.Fatal("bad")
	}
}
