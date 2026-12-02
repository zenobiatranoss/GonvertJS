package micro

import "testing"

func TestCaseFields(t *testing.T) {
	c := Case{Name: "n", InputPath: "p", Description: "d"}
	if c.Description != "d" {
		t.Fatalf("%#v", c)
	}
}
