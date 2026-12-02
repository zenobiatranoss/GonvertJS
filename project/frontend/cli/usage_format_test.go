package cli

import "testing"

func TestUsageFormat(t *testing.T) {
	if Usage(Command{Name: "a", Description: "b"}) == "" {
		t.Fatal("empty")
	}
}
