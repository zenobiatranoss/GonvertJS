package coverage

import "testing"

func TestReport(t *testing.T) {
	r := Report{Name: "all", Percent: 90.5}
	if r.Percent <= 0 {
		t.Fatalf("%#v", r)
	}
}
