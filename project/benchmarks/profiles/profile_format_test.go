package profiles

import "testing"

func TestProfileFormat(t *testing.T) {
	p := Profile{Format: "json"}
	if p.Format != "json" {
		t.Fatalf("%#v", p)
	}
}
