package cli

import "testing"

func TestFlagRequired(t *testing.T) {
	f := Flag{Required: true}
	if !f.Required {
		t.Fatalf("%#v", f)
	}
}
