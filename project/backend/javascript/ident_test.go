package javascript

import "testing"

func TestIdent(t *testing.T) {
	if Ident("a-b") != "a_b" {
		t.Fatal(Ident("a-b"))
	}
}
