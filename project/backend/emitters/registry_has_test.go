package emitters

import "testing"

func TestRegistryHas(t *testing.T) {
	r := NewRegistry()
	r.Register(countEmitter{})
	if !r.Has("count") {
		t.Fatal("expected")
	}
}
