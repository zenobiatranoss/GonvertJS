package cli

import "testing"

func TestCommandNames(t *testing.T) {
	if CommandNames([]Command{{Name: "c"}})[0] != "c" {
		t.Fatal("bad")
	}
}
