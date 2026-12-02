package emitters

import "testing"

func TestResultHasCode(t *testing.T) {
	if !(Result{Code: "c"}).HasCode() {
		t.Fatal("expected")
	}
}
