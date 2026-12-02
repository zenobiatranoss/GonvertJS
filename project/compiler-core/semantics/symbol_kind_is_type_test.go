package semantics

import "testing"

func TestSymbolKindIsType(t *testing.T) {
	if !SymbolType.IsType() {
		t.Fatal("expected")
	}
}
