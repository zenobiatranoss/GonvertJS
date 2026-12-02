package parser

import (
	"go/ast"
	"testing"
)

func TestFileAST(t *testing.T) {
	f := FileAST{Path: "a.go", AST: &ast.File{}}
	if f.Path == "" || f.AST == nil {
		t.Fatalf("%#v", f)
	}
}
