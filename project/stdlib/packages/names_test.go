package packages

import "testing"

func TestCorePackageNames(t *testing.T) {
	if len(CorePackageNames) == 0 {
		t.Fatal("expected names")
	}
	seen := map[string]bool{}
	for _, n := range CorePackageNames {
		if n == "" || seen[n] {
			t.Fatalf("bad name %q", n)
		}
		seen[n] = true
	}
}
