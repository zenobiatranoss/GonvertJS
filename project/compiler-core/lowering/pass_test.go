package lowering

import (
	"go/ast"
	"testing"
)

type nopPass struct{}

func (nopPass) Name() string        { return "nop" }
func (nopPass) Run(*ast.File) error { return nil }

func TestPassInterface(t *testing.T) {
	var p Pass = nopPass{}
	if p.Name() != "nop" {
		t.Fatalf("got %q", p.Name())
	}
}
