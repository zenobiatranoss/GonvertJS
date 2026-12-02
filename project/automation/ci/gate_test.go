package ci

import "testing"

func TestGate(t *testing.T) {
	g := Gate{Name: "test", Command: "go test ./...", Required: true}
	if !g.Required || g.Name == "" {
		t.Fatalf("unexpected: %#v", g)
	}
}
