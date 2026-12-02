package governance

import "testing"

func TestPolicy(t *testing.T) {
	p := Policy{Name: "release", Description: "release process"}
	if p.Name == "" {
		t.Fatalf("unexpected: %#v", p)
	}
}
