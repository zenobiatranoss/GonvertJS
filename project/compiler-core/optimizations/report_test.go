package optimizations

import "testing"

func TestReport(t *testing.T) {
	r := Report{Pass: "dead-code", BytesBefore: 10, BytesAfter: 8, Changed: true}
	if !r.Changed || r.BytesAfter >= r.BytesBefore {
		t.Fatalf("unexpected: %#v", r)
	}
}
