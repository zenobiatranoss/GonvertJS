package micro

import "testing"

func TestCaseHasDescription(t *testing.T) {
	if !(Case{Description: "d"}).HasDescription() {
		t.Fatal("expected")
	}
}
