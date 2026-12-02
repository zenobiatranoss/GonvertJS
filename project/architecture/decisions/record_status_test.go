package decisions

import "testing"

func TestRecordStatus(t *testing.T) {
	r := Record{Status: StatusAccepted}
	if r.Status != StatusAccepted {
		t.Fatalf("%#v", r)
	}
}
