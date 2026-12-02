package codegen

import "testing"

func TestImportHasModule(t *testing.T) {
	if !(Import{Module: "m"}).HasModule() {
		t.Fatal("expected")
	}
}
