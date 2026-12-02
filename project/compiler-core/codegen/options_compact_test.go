package codegen

import "testing"

func TestOptionsCompact(t *testing.T) {
	o := Options{Compact: true}
	if !o.Compact {
		t.Fatalf("%#v", o)
	}
}
