package codegen

import "testing"

func TestIsValidModuleFormat(t *testing.T) {
	if !IsValidModuleFormat("esm") {
		t.Fatal("esm")
	}
	if IsValidModuleFormat("no") {
		t.Fatal("no")
	}
}
