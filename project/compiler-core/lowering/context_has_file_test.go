package lowering

import "testing"

func TestContextHasFile(t *testing.T) {
	c := Context{FileName: "f"}
	if !c.HasFile() {
		t.Fatal("expected")
	}
}
