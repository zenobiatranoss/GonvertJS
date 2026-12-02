package corpus

import "testing"

func TestResultIsZero(t *testing.T) {
	if !(Result{}).IsZero() {
		t.Fatal("expected")
	}
}
