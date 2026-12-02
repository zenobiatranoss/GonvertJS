package integration

import "testing"

func TestCase(t *testing.T) {
	c := Case{Name: "x", Source: "package main"}
	if c.Name != "x" {
		t.Fatalf("unexpected: %#v", c)
	}
}
