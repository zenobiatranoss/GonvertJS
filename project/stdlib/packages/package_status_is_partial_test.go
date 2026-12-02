package packages

import "testing"

func TestPackageStatusIsPartial(t *testing.T) {
	if !(PackageStatus{Status: StatusPartial}).IsPartial() {
		t.Fatal("expected")
	}
}
