package profiles

import "testing"

func TestReport(t *testing.T) {
	r := Report{Profiles: []Profile{{Name: "cpu", Format: "pprof", Path: "cpu.pprof"}}}
	if len(r.Profiles) != 1 {
		t.Fatal("expected profile")
	}
}
