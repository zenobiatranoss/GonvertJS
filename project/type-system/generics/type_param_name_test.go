package generics

import "testing"

func TestTypeParamName(t *testing.T) {
	tp := TypeParam{Name: "T"}
	if tp.Name != "T" {
		t.Fatalf("%#v", tp)
	}
}
