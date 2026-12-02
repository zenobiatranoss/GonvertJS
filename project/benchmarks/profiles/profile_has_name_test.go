package profiles

import "testing"

func TestProfileHasName(t *testing.T) {
	if !(Profile{Name: "n"}).HasName() {
		t.Fatal("expected")
	}
}
