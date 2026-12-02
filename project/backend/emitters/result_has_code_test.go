package emitters

import "testing"

func TestResultHasCode(t *testing.T) {
	if !(Result{Code: "x"}).HasCode() {
		t.Fatal("expected")
	}
}
