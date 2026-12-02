package emitters

import "testing"

type countEmitter struct{}

func (countEmitter) Kind() string { return "count" }

func TestRegistryCount(t *testing.T) {
	r := NewRegistry()
	r.Register(countEmitter{})
	if r.Count() != 1 {
		t.Fatal(r.Count())
	}
}
