package codegen

import "testing"

func TestImportAlias(t *testing.T) {
	i := Import{Alias: "a"}
	if i.Alias != "a" {
		t.Fatalf("%#v", i)
	}
}
