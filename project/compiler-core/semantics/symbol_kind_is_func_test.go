package semantics

import "testing"

func TestSymbolKindIsFunc(t *testing.T) {
	if !SymbolFunc.IsFunc() {
		t.Fatal("expected")
	}
}
