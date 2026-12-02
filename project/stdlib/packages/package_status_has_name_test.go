package packages

import "testing"

func TestPackageStatusHasName(t *testing.T) {
	if !(PackageStatus{Name: "n"}).HasName() {
		t.Fatal("expected")
	}
}
