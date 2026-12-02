package lowering

import "testing"

func TestPassNames(t *testing.T) {
	names := []string{PassNormalize, PassDesugar, PassControlFlow, PassClosure, PassDefer}
	seen := map[string]bool{}
	for _, n := range names {
		if n == "" || seen[n] {
			t.Fatalf("bad name %q", n)
		}
		seen[n] = true
	}
}
