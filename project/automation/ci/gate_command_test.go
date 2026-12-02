package ci

import "testing"

func TestGateCommand(t *testing.T) {
	g := Gate{Command: "c"}
	if g.Command != "c" {
		t.Fatalf("%#v", g)
	}
}
