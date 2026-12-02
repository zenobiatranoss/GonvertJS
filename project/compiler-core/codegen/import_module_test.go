package codegen

import "testing"

func TestImportModule(t *testing.T) {
	i := Import{Module: "m"}
	if i.Module != "m" {
		t.Fatalf("%#v", i)
	}
}
