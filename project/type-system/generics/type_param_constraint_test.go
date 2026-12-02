package generics

import "testing"

func TestTypeParamConstraint(t *testing.T) {
	tp := TypeParam{Constraint: "c"}
	if tp.Constraint != "c" {
		t.Fatalf("%#v", tp)
	}
}
