package codegen

import "testing"

func TestParseModuleFormat(t *testing.T) {
	f, ok := ParseModuleFormat("esm")
	if !ok || f != ModuleESM {
		t.Fatalf("%v %v", f, ok)
	}
	if _, ok := ParseModuleFormat("bad"); ok {
		t.Fatal("expected false")
	}
}
