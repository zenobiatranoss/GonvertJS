package lowering

import "testing"

func TestContextPackage(t *testing.T) {
	c := Context{PackageName: "p"}
	if c.PackageName != "p" {
		t.Fatalf("%#v", c)
	}
}
