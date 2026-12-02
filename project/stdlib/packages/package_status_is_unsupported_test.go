package packages

import "testing"

func TestPackageStatusIsUnsupported(t *testing.T) {
	if !(PackageStatus{Status: StatusUnsupported}).IsUnsupported() {
		t.Fatal("expected")
	}
}
