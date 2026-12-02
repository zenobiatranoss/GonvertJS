package optimizations

import "testing"

func TestReportIsChanged(t *testing.T) {
	if !(Report{Changed: true}).IsChanged() {
		t.Fatal("expected")
	}
}
