package linters

import "testing"

func TestRule(t *testing.T) {
	r := Rule{Name: "no-unsafe", Description: "avoid unsafe", Enabled: true}
	if !r.Enabled {
		t.Fatalf("unexpected: %#v", r)
	}
}
