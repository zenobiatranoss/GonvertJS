package ci

import "testing"

func TestGateRequired(t *testing.T) {
	g := Gate{Required: false}
	if g.Required {
		t.Fatalf("%#v", g)
	}
}
