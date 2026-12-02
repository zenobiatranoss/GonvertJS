package typechecker

import "testing"

func TestScopeKindBlock(t *testing.T) {
	if ScopeBlock == "" {
		t.Fatal("empty")
	}
}
