package ir

import "testing"

func TestFunctionCount(t *testing.T) {
	if FunctionCount([]Function{{}}) != 1 {
		t.Fatal("bad")
	}
}
