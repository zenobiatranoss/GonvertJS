package diagnostics

import "testing"

func TestReportEmpty(t *testing.T) {
	var r Report
	if r.HasErrors() {
		t.Fatal("unexpected")
	}
}
