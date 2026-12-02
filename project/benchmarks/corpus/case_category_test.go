package corpus

import "testing"

func TestCaseCategory(t *testing.T) {
	c := Case{Category: "c"}
	if c.Category != "c" {
		t.Fatalf("%#v", c)
	}
}
