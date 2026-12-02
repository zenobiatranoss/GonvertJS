package optimizations

import "testing"

func TestReportChanged(t *testing.T) {
	r := Report{Changed: false}
	if r.Changed {
		t.Fatalf("%#v", r)
	}
}
