package specs

import "testing"

func TestRegistryEmpty(t *testing.T) {
	r := NewRegistry()
	if _, ok := r.Get("x"); ok {
		t.Fatal("unexpected")
	}
}
