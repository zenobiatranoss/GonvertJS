package javascript

import "testing"

func TestSanitizeIdent(t *testing.T) {
	if got := SanitizeIdent(""); got != "_" {
		t.Fatalf("got %q", got)
	}
	if got := SanitizeIdent("foo-bar"); got != "foo_bar" {
		t.Fatalf("got %q", got)
	}
	if got := SanitizeIdent("abc123"); got != "abc123" {
		t.Fatalf("got %q", got)
	}
}
