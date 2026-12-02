package micro

import "testing"

func TestCaseHasInputPath(t *testing.T) {
	if !(Case{InputPath: "p"}).HasInputPath() {
		t.Fatal("expected")
	}
}
