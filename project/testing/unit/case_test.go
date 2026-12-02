package unit

import "testing"

func TestCase(t *testing.T) {
	c := Case{Name: "TestX"}
	if c.Name != "TestX" {
		t.Fatalf("unexpected: %#v", c)
	}
}
