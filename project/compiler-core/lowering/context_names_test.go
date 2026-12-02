package lowering

import "testing"

func TestWithFile(t *testing.T) {
	c := WithFile("main", "main.go")
	if c.PackageName != "main" {
		t.Fatalf("%#v", c)
	}
}
