package generics

import "testing"

func TestConstraintKindValues(t *testing.T) {
	if ConstraintAny == "" {
		t.Fatal("empty")
	}
}
