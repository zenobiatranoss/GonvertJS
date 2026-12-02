package cli

import "testing"

func TestFlagCount(t *testing.T) {
	if FlagCount([]Flag{{}}) != 1 {
		t.Fatal("bad")
	}
}
