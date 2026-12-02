package codegen

import "testing"

func TestSymbolKind(t *testing.T) {
	s := Symbol{Name: "n", Exported: false, Kind: "var"}
	if s.Kind != "var" {
		t.Fatalf("%#v", s)
	}
}
