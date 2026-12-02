package lowering

import (
	"go/ast"
	"testing"
)

type namePass struct{ name string }

func (p namePass) Name() string      { return p.name }
func (namePass) Run(*ast.File) error { return nil }
func TestPipelinePasses(t *testing.T) {
	p := NewPipeline(namePass{name: "a"}, namePass{name: "b"})
	if p == nil {
		t.Fatal("nil")
	}
}
