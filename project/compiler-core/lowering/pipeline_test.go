package lowering

import (
	"go/ast"
	"testing"
)

type noopPass struct{}

func (noopPass) Name() string        { return "noop" }
func (noopPass) Run(*ast.File) error { return nil }

func TestPipelineRun(t *testing.T) {
	p := NewPipeline(noopPass{})
	if err := p.Run(&ast.File{}); err != nil {
		t.Fatal(err)
	}
}
