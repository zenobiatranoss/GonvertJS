package profiles

import "testing"

func TestReportCount(t *testing.T) {
	r := Report{Profiles: []Profile{{}}}
	if r.Count() != 1 {
		t.Fatal(r.Count())
	}
}
