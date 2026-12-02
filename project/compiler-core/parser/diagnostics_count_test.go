package parser

import "testing"

func TestCount(t *testing.T) {
	if Count([]Diagnostic{{}, {}}) != 2 {
		t.Fatal("bad")
	}
}
