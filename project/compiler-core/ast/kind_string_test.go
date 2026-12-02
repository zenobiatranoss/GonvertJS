package ast

import "testing"

func TestKindString(t *testing.T) {
	if KindFile.String() != "file" {
		t.Fatal(KindFile.String())
	}
}
