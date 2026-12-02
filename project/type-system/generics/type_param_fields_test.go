package generics

import "testing"

func TestTypeParamFields(t *testing.T) {
	p := TypeParam{Name: "T", Constraint: "any"}
	if p.Constraint != "any" {
		t.Fatalf("%#v", p)
	}
}
