package generics

import "testing"

func TestConstraintCheckHasParam(t *testing.T) {
	if !(ConstraintCheck{Param: "T"}).HasParam() {
		t.Fatal("expected")
	}
}
