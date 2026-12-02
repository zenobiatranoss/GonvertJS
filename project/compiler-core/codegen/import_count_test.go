package codegen

import "testing"

func TestImportCount(t *testing.T) {
	if ImportCount([]Import{{}}) != 1 {
		t.Fatal("bad")
	}
}
