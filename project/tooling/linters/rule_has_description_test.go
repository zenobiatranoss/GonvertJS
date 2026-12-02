package linters

import "testing"

func TestRuleHasDescription(t *testing.T) {
	if !(Rule{Description: "d"}).HasDescription() {
		t.Fatal("expected")
	}
}
