package lowering

import (
	"go/ast"
	"testing"
)

func TestPipelineEmpty(t *testing.T) {
	p := NewPipeline()
	if err := p.Run(&ast.File{}); err != nil {
		t.Fatal(err)
	}
}
