package corpus

import "testing"

func TestCaseHasCategory(t *testing.T) {
	if !(Case{Category: "c"}).HasCategory() {
		t.Fatal("expected")
	}
}
