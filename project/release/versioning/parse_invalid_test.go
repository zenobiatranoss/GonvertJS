package versioning

import "testing"

func TestParseInvalid(t *testing.T) {
	if _, err := Parse("1.2"); err == nil {
		t.Fatal("expected error")
	}
}
