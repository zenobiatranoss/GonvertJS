package lowering

import (
	"go/ast"
	"testing"
)

func TestRewriteFuncType(t *testing.T) {
	var f RewriteFunc = func(n ast.Node) (ast.Node, bool) { return n, false }
	n, ok := f(nil)
	if ok || n != nil {
		t.Fatal("unexpected")
	}
}
