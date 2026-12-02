package profiles

import "testing"

func TestReportEmpty(t *testing.T) {
	r := Report{}
	if len(r.Profiles) != 0 {
		t.Fatal("expected empty")
	}
}
