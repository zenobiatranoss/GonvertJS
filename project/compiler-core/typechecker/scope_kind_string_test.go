package typechecker

import "testing"

func TestScopeKindString(t *testing.T) {
	if ScopePackage.String() != "package" {
		t.Fatal(ScopePackage.String())
	}
}
