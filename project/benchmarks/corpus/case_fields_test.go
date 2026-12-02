package corpus

import "testing"

func TestCaseFields(t *testing.T) {
	c := Case{Name: "n", Path: "p", Category: "c"}
	if c.Category != "c" {
		t.Fatalf("%#v", c)
	}
}
