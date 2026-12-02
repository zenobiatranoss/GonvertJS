package codegen

import "testing"

func TestImportIsZero(t *testing.T) {
	if !(Import{}).IsZero() {
		t.Fatal("expected")
	}
}
