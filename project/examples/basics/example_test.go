package basics

import "testing"

func TestExample(t *testing.T) {
	e := Example{Name: "hello", Path: "hello/main.go", Description: "hello world"}
	if e.Name != "hello" {
		t.Fatalf("unexpected: %#v", e)
	}
}
