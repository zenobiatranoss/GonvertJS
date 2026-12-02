package emitters

import "testing"

func TestContextFields(t *testing.T) {
	c := Context{PackageName: "p", FileName: "f", Indent: 1}
	if c.FileName != "f" {
		t.Fatalf("%#v", c)
	}
}
