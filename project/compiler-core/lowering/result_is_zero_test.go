package lowering

import "testing"

func TestResultIsZero(t *testing.T) {
	if !(Result{}).IsZero() {
		t.Fatal("expected")
	}
}
