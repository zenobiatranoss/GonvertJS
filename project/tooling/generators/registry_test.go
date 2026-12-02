package generators

import "testing"

type testGen struct{ name string }

func (g testGen) Name() string { return g.name }
func (g testGen) Run() error   { return nil }

func TestRegistry(t *testing.T) {
	var r Registry
	r.Add(testGen{name: "g"})
	if len(r.List()) != 1 {
		t.Fatal("expected one generator")
	}
}
