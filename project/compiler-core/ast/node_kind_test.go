package ast

import "testing"

func TestNodeKindValues(t *testing.T) {
	if KindFile == "" || KindFuncDecl == "" {
		t.Fatal("empty")
	}
}
