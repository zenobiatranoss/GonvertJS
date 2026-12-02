package reflection

import "testing"

func TestRegistryEmpty(t *testing.T) {
	r := NewRegistry()
	if _, ok := r.Lookup("x"); ok {
		t.Fatal("unexpected")
	}
}
