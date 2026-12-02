package decisions

import "testing"

func TestRecordHasID(t *testing.T) {
	if !(Record{ID: "1"}).HasID() {
		t.Fatal("expected")
	}
}
