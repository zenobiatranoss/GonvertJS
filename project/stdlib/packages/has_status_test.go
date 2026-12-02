package packages

import "testing"

func TestHasStatus(t *testing.T) {
	if !HasStatus([]PackageStatus{{Status: StatusSupported}}, StatusSupported) {
		t.Fatal("expected")
	}
}
