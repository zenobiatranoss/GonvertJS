package codegen

import "testing"

func TestSymbolName(t *testing.T) {
	s := Symbol{Name: "n"}
	if s.Name != "n" {
		t.Fatalf("%#v", s)
	}
}
