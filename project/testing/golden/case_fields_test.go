package golden

import "testing"

func TestCaseFields(t *testing.T) {
	c := Case{Name: "n", Input: "i", Expected: "e"}
	if c.Input != "i" {
		t.Fatalf("%#v", c)
	}
}
