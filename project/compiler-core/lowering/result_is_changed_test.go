package lowering

import "testing"

func TestResultIsChanged(t *testing.T) {
	if !(Result{Changed: true}).IsChanged() {
		t.Fatal("expected")
	}
}
