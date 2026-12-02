package coverage

import "testing"

func TestReportIsZero(t *testing.T) {
	if !(Report{}).IsZero() {
		t.Fatal("expected zero")
	}
	if (Report{Name: "x"}).IsZero() {
		t.Fatal("expected nonzero")
	}
}
