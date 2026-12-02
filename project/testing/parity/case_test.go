package parity

import "testing"

func TestCase(t *testing.T) {
	c := Case{Name: "c1", Source: "package main"}
	if c.Name != "c1" {
		t.Fatalf("%#v", c)
	}
}
