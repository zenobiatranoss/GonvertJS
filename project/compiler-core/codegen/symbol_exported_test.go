package codegen

import "testing"

func TestSymbolExported(t *testing.T) {
	s := Symbol{Exported: true}
	if !s.Exported {
		t.Fatalf("%#v", s)
	}
}
