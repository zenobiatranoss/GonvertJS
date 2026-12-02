package emitters

import "testing"

func TestKindFuncDecl(t *testing.T) {
	if KindFuncDecl == "" {
		t.Fatal("empty")
	}
}
