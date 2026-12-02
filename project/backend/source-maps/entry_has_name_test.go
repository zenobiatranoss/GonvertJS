package sourcemaps

import "testing"

func TestEntryHasName(t *testing.T) {
	if !(Entry{Name: "n"}).HasName() {
		t.Fatal("expected")
	}
}
