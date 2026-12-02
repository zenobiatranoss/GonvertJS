package lowering

import (
	"go/ast"
	"testing"
)

type np struct{ n string }

func (p np) Name() string      { return p.n }
func (np) Run(*ast.File) error { return nil }
func TestPipelineNames(t *testing.T) {
	p := NewPipeline(np{"a"}, np{"b"})
	names := p.Names()
	if len(names) != 2 || names[0] != "a" || names[1] != "b" {
		t.Fatalf("%#v", names)
	}
}
