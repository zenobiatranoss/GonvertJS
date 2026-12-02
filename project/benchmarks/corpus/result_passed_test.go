package corpus

import "testing"

func TestResultPassedOK(t *testing.T) {
	if !(Result{Passed: true}).PassedOK() {
		t.Fatal("expected")
	}
}
