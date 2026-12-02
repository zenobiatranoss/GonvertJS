package micro

import "testing"

func TestCase(t *testing.T) {
	c := Case{Name: "parse", InputPath: "testdata/a.go", Description: "parse"}
	if c.Name != "parse" {
		t.Fatalf("unexpected: %#v", c)
	}
}
