package codegen

import "testing"

func TestModuleFormatString2(t *testing.T) {
	if ModuleESM.String() != "esm" {
		t.Fatal(ModuleESM.String())
	}
}
