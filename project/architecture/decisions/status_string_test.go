package decisions

import "testing"

func TestStatusString(t *testing.T) {
	if StatusAccepted.String() != "accepted" {
		t.Fatal(StatusAccepted.String())
	}
}
