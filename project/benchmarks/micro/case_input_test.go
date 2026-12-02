package micro

import "testing"

func TestCaseInput(t *testing.T) {
	c := Case{InputPath: "i"}
	if c.InputPath != "i" {
		t.Fatalf("%#v", c)
	}
}
