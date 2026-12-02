package emitters

import "testing"

func TestResultIsConsumed(t *testing.T) {
	if !(Result{Consumed: true}).IsConsumed() {
		t.Fatal("expected")
	}
}
