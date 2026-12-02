package interfaces

import "testing"

func TestMethodHasSignature(t *testing.T) {
	if !(Method{Signature: "s"}).HasSignature() {
		t.Fatal("expected")
	}
}
