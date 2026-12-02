package optimizations

import "testing"

func TestReportHasReduction(t *testing.T) {
	if !(Report{BytesBefore: 2, BytesAfter: 1}).HasReduction() {
		t.Fatal("expected")
	}
}
