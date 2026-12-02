package semantics

import "testing"

func TestSymbolKindString(t *testing.T) {
	if SymbolVar.String() != "var" {
		t.Fatal(SymbolVar.String())
	}
}
