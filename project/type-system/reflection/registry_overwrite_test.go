package reflection

import "testing"

func TestRegistryOverwrite(t *testing.T) {
	r := NewRegistry()
	r.Register(TypeInfo{Name: "N", Kind: "a"})
	r.Register(TypeInfo{Name: "N", Kind: "b"})
	v, _ := r.Lookup("N")
	if v.Kind != "b" {
		t.Fatalf("%#v", v)
	}
}
