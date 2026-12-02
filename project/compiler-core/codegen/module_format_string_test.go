package codegen

import "testing"

func TestModuleFormatString(t *testing.T) {
	if string(ModuleCommonJS) != "commonjs" {
		t.Fatal(ModuleCommonJS)
	}
}
