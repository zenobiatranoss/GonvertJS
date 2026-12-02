package optimizations

import "testing"

func TestPassNames(t *testing.T) {
	names := []string{PassDeadCode, PassConstantFold, PassInlineSimple, PassUnusedBindings}
	seen := map[string]bool{}
	for _, n := range names {
		if n == "" || seen[n] {
			t.Fatalf("bad name %q", n)
		}
		seen[n] = true
	}
}
