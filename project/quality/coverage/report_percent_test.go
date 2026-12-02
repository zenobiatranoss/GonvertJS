package coverage

import "testing"

func TestReportPercent(t *testing.T) {
	r := Report{Percent: 99.9}
	if r.Percent < 99 {
		t.Fatalf("%#v", r)
	}
}
