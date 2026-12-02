package ast

import "testing"

func TestIsIdent(t *testing.T) {
	if !IsIdent(KindIdent) {
		t.Fatal("expected")
	}
}
