package codegen

import "testing"

func TestImportHasName(t *testing.T) {
	if !(Import{Name: "n"}).HasName() {
		t.Fatal("expected")
	}
}
