package packages

import "testing"

func TestPackageStatusIsZero(t *testing.T) {
	if !(PackageStatus{}).IsZero() {
		t.Fatal("expected")
	}
}
