package codegen

import "testing"

func TestOutputMap(t *testing.T) {
	o := Output{SourceMap: []byte("m")}
	if string(o.SourceMap) != "m" {
		t.Fatalf("%#v", o)
	}
}
