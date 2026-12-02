package typechecker

import "testing"

func TestScopeKindFile(t *testing.T) {
	if ScopeFile == "" {
		t.Fatal("empty")
	}
}
