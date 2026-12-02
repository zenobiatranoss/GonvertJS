package reflection

import "testing"

func TestRegistryCount(t *testing.T) {
	r := NewRegistry()
	r.Register(TypeInfo{Name: "A"})
	if r.Count() != 1 {
		t.Fatal(r.Count())
	}
}
