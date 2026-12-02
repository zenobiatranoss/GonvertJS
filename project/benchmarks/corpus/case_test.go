package corpus

import "testing"

func TestCase(t *testing.T) {
	c := Case{Name: "f1", Path: "corpus/f1", Category: "core"}
	if c.Category != "core" {
		t.Fatalf("unexpected: %#v", c)
	}
}
