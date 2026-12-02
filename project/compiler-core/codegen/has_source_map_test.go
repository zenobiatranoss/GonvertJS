package codegen

import "testing"

func TestOutputHasSourceMap(t *testing.T) {
	if !(Output{SourceMap: []byte("m")}).HasSourceMap() {
		t.Fatal("expected")
	}
}
