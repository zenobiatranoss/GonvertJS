package cli

import "testing"

func TestFlagNames(t *testing.T) {
	if FlagNames([]Flag{{Name: "a"}})[0] != "a" {
		t.Fatal("bad")
	}
}
