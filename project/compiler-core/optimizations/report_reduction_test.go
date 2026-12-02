package optimizations

import "testing"

func TestReportReduction(t *testing.T) {
	r := Report{BytesBefore: 10, BytesAfter: 7}
	if r.Reduction() != 3 {
		t.Fatal(r.Reduction())
	}
}
