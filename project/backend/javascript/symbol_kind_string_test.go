package javascript

import "testing"

func TestSymbolKindString(t *testing.T) {
	if string(SymbolFunction) != "function" {
		t.Fatal(SymbolFunction)
	}
}
