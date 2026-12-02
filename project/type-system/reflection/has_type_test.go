package reflection

import "testing"

func TestRegistryHas(t *testing.T) {
	r := NewRegistry()
	r.Register(TypeInfo{Name: "T"})
	if !r.Has("T") {
		t.Fatal("expected")
	}
}
