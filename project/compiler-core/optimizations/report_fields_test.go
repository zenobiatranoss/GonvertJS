package optimizations

import "testing"

func TestReportFields(t *testing.T) {
	r := Report{Pass: "p", BytesBefore: 2, BytesAfter: 1, Changed: true}
	if r.Pass != "p" {
		t.Fatalf("%#v", r)
	}
}
