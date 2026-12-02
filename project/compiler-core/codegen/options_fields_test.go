package codegen

import "testing"

func TestOptionsFields(t *testing.T) {
	o := Options{ModuleFormat: ModuleESM, SourceMap: true, Compact: true}
	if !o.Compact {
		t.Fatalf("%#v", o)
	}
}
