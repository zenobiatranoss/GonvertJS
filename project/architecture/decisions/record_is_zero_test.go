package decisions

import "testing"

func TestRecordIsZero(t *testing.T) {
	if !(Record{}).IsZero() {
		t.Fatal("expected")
	}
}
