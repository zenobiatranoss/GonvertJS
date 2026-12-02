package cli

import "testing"

func TestUsage(t *testing.T) {
	got := Usage(Command{Name: "go2js", Description: "compile"})
	if got != "go2js - compile" {
		t.Fatalf("got %q", got)
	}
}
