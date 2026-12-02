package cli

import "testing"

func TestCommandHasDescription(t *testing.T) {
	if !(Command{Description: "d"}).HasDescription() {
		t.Fatal("expected")
	}
}
