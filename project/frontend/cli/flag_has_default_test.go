package cli

import "testing"

func TestFlagHasDefault(t *testing.T) {
	if !(Flag{Default: "d"}).HasDefault() {
		t.Fatal("expected")
	}
}
