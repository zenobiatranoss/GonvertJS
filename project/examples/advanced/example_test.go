package advanced

import "testing"

func TestExample(t *testing.T) {
	e := Example{Name: "generics", Path: "advanced/generics.go", Description: "generics"}
	if e.Name != "generics" {
		t.Fatalf("unexpected: %#v", e)
	}
}
