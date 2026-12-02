package decisions

import "testing"

func TestRecordContext(t *testing.T) {
	r := Record{Context: "c"}
	if r.Context != "c" {
		t.Fatalf("%#v", r)
	}
}
