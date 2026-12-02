package decisions

import "testing"

func TestRecordHasIDTitle(t *testing.T) {
	if !(Record{ID: "1", Title: "t"}).HasIDTitle() {
		t.Fatal("expected")
	}
}
