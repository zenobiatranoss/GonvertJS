package codegen

import "testing"

func TestUnit(t *testing.T) {
	u := Unit{Package: "main", Name: "main.go"}
	if u.Package != "main" {
		t.Fatalf("unexpected: %#v", u)
	}
}
