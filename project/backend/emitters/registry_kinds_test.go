package emitters

import "testing"

type e struct{ k string }

func (x e) Kind() string { return x.k }
func TestRegistryKinds(t *testing.T) {
	r := NewRegistry()
	r.Register(e{"a"})
	if len(r.Kinds()) != 1 {
		t.Fatal(r.Kinds())
	}
}
