package ir

import "testing"

func TestFunctionNames(t *testing.T) {
	if FunctionNames([]Function{{Name: "f"}})[0] != "f" {
		t.Fatal("bad")
	}
}
