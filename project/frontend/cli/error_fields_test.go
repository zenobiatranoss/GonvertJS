package cli

import "testing"

func TestUsageErrorFields(t *testing.T) {
	e := &UsageError{Command: "c", Message: "m"}
	if e.Message != "m" {
		t.Fatalf("%#v", e)
	}
}
