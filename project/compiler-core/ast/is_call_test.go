package ast

import "testing"

func TestIsCall(t *testing.T) {
	if !IsCall(KindCall) {
		t.Fatal("expected")
	}
}
