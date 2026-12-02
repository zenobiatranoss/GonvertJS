package packages

import "testing"

func TestPackageStatusFields(t *testing.T) {
	s := PackageStatus{Name: "fmt", Status: StatusSupported, Notes: "n"}
	if s.Notes != "n" {
		t.Fatalf("%#v", s)
	}
}
