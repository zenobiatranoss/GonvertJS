package integration

import "testing"

func TestCaseName(t *testing.T) {
	c := Case{Name: "hello", Source: "package main"}
	if c.Name == "" {
		t.Fatalf("%#v", c)
	}
}
