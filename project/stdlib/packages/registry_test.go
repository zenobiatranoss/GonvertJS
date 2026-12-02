package packages

import "testing"

func TestRegistry(t *testing.T) {
	r := NewRegistry()
	r.Set(PackageStatus{Name: "fmt", Status: StatusSupported})
	s, ok := r.Get("fmt")
	if !ok || s.Status != StatusSupported {
		t.Fatalf("%#v %v", s, ok)
	}
}
