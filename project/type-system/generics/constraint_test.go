package generics

import "testing"

func TestConstraintKinds(t *testing.T) {
	kinds := []ConstraintKind{ConstraintAny, ConstraintComparable, ConstraintUnion, ConstraintApprox}
	seen := map[ConstraintKind]bool{}
	for _, k := range kinds {
		if k == "" || seen[k] {
			t.Fatalf("invalid kind %q", k)
		}
		seen[k] = true
	}
}
