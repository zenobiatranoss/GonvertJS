package packages

import "testing"

func TestPackageStatusHasNotes(t *testing.T) {
	if !(PackageStatus{Notes: "n"}).HasNotes() {
		t.Fatal("expected")
	}
}
