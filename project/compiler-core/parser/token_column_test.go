package parser

import "testing"

func TestTokenColumn(t *testing.T) {
	tk := Token{Column: 9}
	if tk.Column != 9 {
		t.Fatalf("%#v", tk)
	}
}
