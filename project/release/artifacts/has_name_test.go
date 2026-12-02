package artifacts

import "testing"

func TestHasName(t *testing.T) {
	if !HasName([]Artifact{{Name: "a"}}, "a") {
		t.Fatal("expected")
	}
}
