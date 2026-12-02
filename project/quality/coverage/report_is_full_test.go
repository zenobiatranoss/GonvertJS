package coverage

import "testing"

func TestReportIsFull(t *testing.T) {
	if !(Report{Percent: 100}).IsFull() {
		t.Fatal("expected")
	}
}
