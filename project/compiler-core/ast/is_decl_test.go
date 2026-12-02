package ast

import "testing"

func TestIsDecl(t *testing.T) {
	if !IsDecl(KindFuncDecl) {
		t.Fatal("expected")
	}
	if IsDecl(KindIdent) {
		t.Fatal("not decl")
	}
}
