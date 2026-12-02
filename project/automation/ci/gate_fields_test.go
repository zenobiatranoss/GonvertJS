package ci

import "testing"

func TestGateFields(t *testing.T) {
	g := Gate{Name: "test", Command: "go test", Required: true}
	if !g.Required {
		t.Fatalf("%#v", g)
	}
}
