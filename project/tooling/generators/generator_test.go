package generators

import "testing"

type noopGen struct{}

func (noopGen) Name() string { return "noop" }
func (noopGen) Run() error   { return nil }
func TestGenerator(t *testing.T) {
	var g Generator = noopGen{}
	if g.Name() != "noop" {
		t.Fatal(g.Name())
	}
}
