package micro

import "testing"

func TestReportCountEmpty(t *testing.T) {
	var r Report
	if r.Count() != 0 {
		t.Fatal("expected 0")
	}
}
