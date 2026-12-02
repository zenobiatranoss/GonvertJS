package lowering

import (
	"go/ast"
	"testing"
)

func TestRewriteResult(t *testing.T) {
	r := RewriteResult{Changed: true}
	if !r.Changed {
		t.Fatal("expected changed")
	}
	var _ RewriteFunc = func(n ast.Node) (ast.Node, bool) { return n, false }
}
