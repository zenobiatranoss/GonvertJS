package generics

import "testing"

func TestTypeParam(t *testing.T) {
	tp := TypeParam{Name: "T", Constraint: "comparable"}
	if tp.Name != "T" || tp.Constraint != "comparable" {
		t.Fatalf("unexpected: %#v", tp)
	}
}
