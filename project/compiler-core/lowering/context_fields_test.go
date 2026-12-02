package lowering

import "testing"

func TestContextFields(t *testing.T) {
	c := Context{PackageName: "p", FileName: "f"}
	if c.FileName != "f" {
		t.Fatalf("%#v", c)
	}
}
