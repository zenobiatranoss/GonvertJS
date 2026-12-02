package golden

import "testing"

func TestCaseExpected(t *testing.T) {
	c := Case{Expected: "e"}
	if c.Expected != "e" {
		t.Fatalf("%#v", c)
	}
}
