package profiles

import "testing"

func TestReportNotes(t *testing.T) {
	r := Report{Notes: "n"}
	if r.Notes != "n" {
		t.Fatalf("%#v", r)
	}
}
