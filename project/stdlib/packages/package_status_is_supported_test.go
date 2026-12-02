package packages

import "testing"

func TestPackageStatusIsSupported(t *testing.T) {
	if !(PackageStatus{Status: StatusSupported}).IsSupported() {
		t.Fatal("expected")
	}
}
