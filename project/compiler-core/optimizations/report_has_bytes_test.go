package optimizations

import "testing"

func TestReportHasBytes(t *testing.T) {
	if !(Report{BytesBefore: 1}).HasBytes() {
		t.Fatal("expected")
	}
}
