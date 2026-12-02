package parser

import "testing"

func TestTokenOffset(t *testing.T) {
	tk := Token{Offset: 9}
	if tk.Offset != 9 {
		t.Fatalf("%#v", tk)
	}
}
