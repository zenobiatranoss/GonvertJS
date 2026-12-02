package decisions

import "testing"

func TestIsAccepted(t *testing.T) {
	if !(Record{Status: StatusAccepted}).IsAccepted() {
		t.Fatal("expected")
	}
}
