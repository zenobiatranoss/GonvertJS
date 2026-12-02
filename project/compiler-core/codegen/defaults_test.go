package codegen

import "testing"

func TestDefaultOptions(t *testing.T) {
	o := DefaultOptions()
	if o.ModuleFormat != ModuleCommonJS {
		t.Fatalf("%#v", o)
	}
}
