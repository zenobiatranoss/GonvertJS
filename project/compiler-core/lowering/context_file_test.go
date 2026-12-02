package lowering

import "testing"

func TestContextFile(t *testing.T) {
	c := Context{FileName: "f"}
	if c.FileName != "f" {
		t.Fatalf("%#v", c)
	}
}
