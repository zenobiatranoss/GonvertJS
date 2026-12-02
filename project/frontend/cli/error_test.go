package cli

import "testing"

func TestUsageError(t *testing.T) {
	e := &UsageError{Command: "go2js", Message: "missing input"}
	if e.Error() != "go2js: missing input" {
		t.Fatalf("got %q", e.Error())
	}
}
