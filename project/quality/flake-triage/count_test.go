package flaketriage

import "testing"

func TestCount(t *testing.T) {
	if Count([]Flake{{}}) != 1 {
		t.Fatal("bad")
	}
}
