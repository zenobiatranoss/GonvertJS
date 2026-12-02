package integration

import "testing"

func TestCaseSource(t *testing.T) {
	c := Case{Source: "s"}
	if c.Source != "s" {
		t.Fatalf("%#v", c)
	}
}
