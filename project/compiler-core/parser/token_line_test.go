package parser

import "testing"

func TestTokenLine(t *testing.T) {
	tk := Token{Line: 3}
	if tk.Line != 3 {
		t.Fatalf("%#v", tk)
	}
}
