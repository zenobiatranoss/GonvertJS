package reflection

import "testing"

func TestRegistry(t *testing.T) {
	r := NewRegistry()
	r.Register(TypeInfo{Name: "pkg.T", Kind: "struct", PkgPath: "pkg"})
	got, ok := r.Lookup("pkg.T")
	if !ok || got.Kind != "struct" {
		t.Fatalf("unexpected: %#v %v", got, ok)
	}
}
