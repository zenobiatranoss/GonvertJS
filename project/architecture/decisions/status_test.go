package decisions

import "testing"

func TestStatusValues(t *testing.T) {
	if StatusProposed == StatusAccepted {
		t.Fatal("same")
	}
}
