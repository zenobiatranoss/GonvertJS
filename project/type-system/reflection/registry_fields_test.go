package reflection

import "testing"

func TestRegistryRegister(t *testing.T) {
	r := NewRegistry()
	r.Register(TypeInfo{Name: "N"})
	if _, ok := r.Lookup("N"); !ok {
		t.Fatal("missing")
	}
}
