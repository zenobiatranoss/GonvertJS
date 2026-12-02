package semantics

import "testing"

func TestSymbolKind(t *testing.T) {
	if SymbolVar == "" || SymbolFunc == "" || SymbolType == "" {
		t.Fatal("empty")
	}
}
