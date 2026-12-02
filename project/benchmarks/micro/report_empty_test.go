package micro

import "testing"

func TestReportEmpty(t *testing.T) {
	var r Report
	if r.AverageNsPerOp() != 0 {
		t.Fatal("expected 0")
	}
}
