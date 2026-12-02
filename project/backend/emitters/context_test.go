package emitters

import "testing"

func TestContext(t *testing.T) {
	c := Context{PackageName: "main", FileName: "main.go", Indent: 2}
	if c.PackageName != "main" || c.Indent != 2 {
		t.Fatalf("unexpected: %#v", c)
	}
}
