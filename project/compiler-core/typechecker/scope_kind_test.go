package typechecker

import "testing"

func TestScopeKindValue(t *testing.T) {
	if ScopePackage == "" {
		t.Fatal("empty")
	}
}
