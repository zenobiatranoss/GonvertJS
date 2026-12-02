package generics

import "testing"

func TestParamCount(t *testing.T) {
	if ParamCount([]TypeParam{{}}) != 1 {
		t.Fatal("bad")
	}
}
