package corpus

import "testing"

func TestResultHasName(t *testing.T) {
	if !(Result{Name: "n"}).HasName() {
		t.Fatal("expected")
	}
}
