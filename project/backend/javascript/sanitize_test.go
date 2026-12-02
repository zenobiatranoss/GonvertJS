package javascript

import "testing"

func TestSanitizeIdentLeadingDigit(t *testing.T) {
	if got := SanitizeIdent("9x"); got != "_x" {
		t.Fatalf("%q", got)
	}
}
