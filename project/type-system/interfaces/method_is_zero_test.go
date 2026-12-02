package interfaces

import "testing"

func TestMethodIsZero(t *testing.T) {
	if !(Method{}).IsZero() {
		t.Fatal("expected")
	}
}
