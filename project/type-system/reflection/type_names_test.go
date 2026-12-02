package reflection

import "testing"

func TestRegistryNames(t *testing.T) {
	r := NewRegistry()
	r.Register(TypeInfo{Name: "T"})
	if len(r.Names()) != 1 {
		t.Fatal(r.Names())
	}
}
