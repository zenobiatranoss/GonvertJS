package profiles

import "testing"

func TestProfile(t *testing.T) {
	p := Profile{Name: "cpu", Format: "pprof", Path: "cpu.pprof"}
	if p.Name == "" {
		t.Fatalf("%#v", p)
	}
}
