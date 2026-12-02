package javascript

import "testing"

func TestSymbol(t *testing.T) {
	s := Symbol{Name: "x", Kind: SymbolValue, Exported: false}
	if s.Kind != SymbolValue {
		t.Fatalf("%#v", s)
	}
}
