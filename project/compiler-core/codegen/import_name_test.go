package codegen

import "testing"

func TestImportName(t *testing.T) {
	i := Import{Name: "n"}
	if i.Name != "n" {
		t.Fatalf("%#v", i)
	}
}
