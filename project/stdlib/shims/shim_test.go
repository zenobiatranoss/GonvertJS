package shims

import "testing"

func TestShim(t *testing.T) {
	s := Shim{Package: "fmt", File: "fmt.js", Symbols: []string{"Println"}}
	if len(s.Symbols) != 1 {
		t.Fatalf("%#v", s)
	}
}
