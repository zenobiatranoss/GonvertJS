package profiles

import "testing"

func TestProfileFields(t *testing.T) {
	p := Profile{Name: "n", Format: "pprof", Path: "p"}
	if p.Format != "pprof" {
		t.Fatalf("%#v", p)
	}
}
