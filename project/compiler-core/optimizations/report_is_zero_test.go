package optimizations

import "testing"

func TestReportIsZero(t *testing.T) {
	if !(Report{}).IsZero() {
		t.Fatal("expected")
	}
}
