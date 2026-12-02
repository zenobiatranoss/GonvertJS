package parser

import "testing"

func TestPosition(t *testing.T) {
	p := Position{File: "a.go", Line: 1, Column: 1}
	if p.File == "" {
		t.Fatalf("%#v", p)
	}
}
