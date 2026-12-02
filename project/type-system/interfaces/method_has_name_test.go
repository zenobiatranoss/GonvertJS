package interfaces

import "testing"

func TestMethodHasName(t *testing.T) {
	if !(Method{Name: "n"}).HasName() {
		t.Fatal("expected")
	}
}
