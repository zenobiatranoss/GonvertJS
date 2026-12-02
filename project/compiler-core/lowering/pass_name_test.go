package lowering

import (
	"go/ast"
	"testing"
)

type p struct{}

func (p) Name() string        { return "x" }
func (p) Run(*ast.File) error { return nil }
func TestPassName(t *testing.T) {
	var pp Pass = p{}
	if pp.Name() != "x" {
		t.Fatal(pp.Name())
	}
}
