package codegen

import "testing"

func TestOptions(t *testing.T) {
	o := Options{ModuleFormat: ModuleCommonJS, SourceMap: true}
	if o.ModuleFormat != ModuleCommonJS || !o.SourceMap {
		t.Fatalf("unexpected: %#v", o)
	}
}
