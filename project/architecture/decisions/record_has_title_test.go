package decisions

import "testing"

func TestRecordHasTitle(t *testing.T) {
	if !(Record{Title: "t"}).HasTitle() {
		t.Fatal("expected")
	}
}
