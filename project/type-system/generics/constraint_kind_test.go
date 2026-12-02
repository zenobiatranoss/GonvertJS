package generics

import "testing"

func TestConstraintKindString(t *testing.T) {
	if string(ConstraintUnion) != "union" {
		t.Fatal(ConstraintUnion)
	}
}
