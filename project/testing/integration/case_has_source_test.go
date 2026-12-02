package integration

import "testing"

func TestCaseHasSource(t *testing.T) {
	if !(Case{Source: "s"}).HasSource() {
		t.Fatal("expected")
	}
}
