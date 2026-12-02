package javascript

import "testing"

func TestSanitizeIdentDollar(t *testing.T) {
	if SanitizeIdent("$x") != "$x" {
		t.Fatal(SanitizeIdent("$x"))
	}
}
