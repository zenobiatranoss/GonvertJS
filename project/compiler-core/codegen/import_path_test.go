package codegen

import "testing"

func TestImportHasAlias(t *testing.T) {
	if !(Import{Alias: "a"}).HasAlias() {
		t.Fatal("expected")
	}
}
