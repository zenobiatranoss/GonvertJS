package coverage

import "testing"

func TestReportName(t *testing.T) {
	r := Report{Name: "n"}
	if r.Name != "n" {
		t.Fatalf("%#v", r)
	}
}
