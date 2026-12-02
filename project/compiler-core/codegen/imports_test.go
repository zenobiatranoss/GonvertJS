package codegen

import "testing"

func TestImport(t *testing.T) {
	i := Import{Module: "./rt", Name: "runtime"}
	if i.Module == "" {
		t.Fatalf("%#v", i)
	}
}
