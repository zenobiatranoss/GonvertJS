package parser

import "testing"

func TestSourceFile(t *testing.T) {
	s := SourceFile{Path: "a.go", Content: []byte("package main")}
	if s.Path != "a.go" || len(s.Content) == 0 {
		t.Fatalf("unexpected: %#v", s)
	}
}
