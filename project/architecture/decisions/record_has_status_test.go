package decisions

import "testing"

func TestRecordHasStatus(t *testing.T) {
	if !(Record{Status: StatusAccepted}).HasStatus() {
		t.Fatal("expected")
	}
}
