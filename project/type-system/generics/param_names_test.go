package generics

import "testing"

func TestParamNames(t *testing.T) {
	if ParamNames([]TypeParam{{Name: "T"}})[0] != "T" {
		t.Fatal("bad")
	}
}
