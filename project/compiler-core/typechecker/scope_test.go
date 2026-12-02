package typechecker

import "testing"

func TestScopeKinds(t *testing.T) {
	kinds := []ScopeKind{ScopePackage, ScopeFile, ScopeFunction, ScopeBlock}
	seen := map[ScopeKind]bool{}
	for _, k := range kinds {
		if k == "" || seen[k] {
			t.Fatalf("bad kind %q", k)
		}
		seen[k] = true
	}
}
