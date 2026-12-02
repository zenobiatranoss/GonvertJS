package decisions

import "testing"

func TestRecordFields(t *testing.T) {
	r := Record{ID: "1", Title: "t", Status: StatusProposed, Context: "c", Decision: "d"}
	if r.Status != StatusProposed {
		t.Fatalf("%#v", r)
	}
}
