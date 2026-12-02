package packages

import "testing"

func TestLookupStatus(t *testing.T) {
	items := []PackageStatus{{Name: "fmt", Status: StatusSupported}}
	s, ok := LookupStatus(items, "fmt")
	if !ok || s.Name != "fmt" {
		t.Fatalf("%#v %v", s, ok)
	}
	if _, ok := LookupStatus(items, "nope"); ok {
		t.Fatal("expected false")
	}
}
