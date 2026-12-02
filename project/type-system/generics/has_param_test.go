package generics

import "testing"

func TestHasParam(t *testing.T) {
	if !HasParam([]TypeParam{{Name: "T"}}, "T") {
		t.Fatal("expected")
	}
}
