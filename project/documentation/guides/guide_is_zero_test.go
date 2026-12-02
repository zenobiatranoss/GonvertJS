package guides

import "testing"

func TestGuideIsZero(t *testing.T) {
	if !(Guide{}).IsZero() {
		t.Fatal("expected")
	}
}
