package emitters

import "testing"

type testEmitter struct{ kind string }

func (e testEmitter) Kind() string { return e.kind }

func TestRegistry(t *testing.T) {
	r := NewRegistry()
	r.Register(testEmitter{kind: KindFuncDecl})
	got, ok := r.Lookup(KindFuncDecl)
	if !ok || got.Kind() != KindFuncDecl {
		t.Fatalf("unexpected: %#v %v", got, ok)
	}
}
