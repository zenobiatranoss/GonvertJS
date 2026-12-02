package codegen

import "testing"

func TestSymbol(t *testing.T) {
	s := Symbol{Name: "main", Exported: true, Kind: "function"}
	if s.Name != "main" || !s.Exported {
		t.Fatalf("unexpected: %#v", s)
	}
}
