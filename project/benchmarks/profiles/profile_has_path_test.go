package profiles

import "testing"

func TestProfileHasPath(t *testing.T) {
	if !(Profile{Path: "p"}).HasPath() {
		t.Fatal("expected")
	}
}
