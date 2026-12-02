package ir

import "testing"

func TestFunctionNameValue(t *testing.T) {
	if (Function{Name: "f"}).NameValue() != "f" {
		t.Fatal("bad")
	}
}
