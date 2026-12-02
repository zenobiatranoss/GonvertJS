package optimizations

import "testing"

func TestReportBytes(t *testing.T) {
	r := Report{BytesBefore: 10, BytesAfter: 5}
	if r.BytesAfter != 5 {
		t.Fatalf("%#v", r)
	}
}
