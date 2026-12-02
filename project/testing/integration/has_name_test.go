package integration

import "testing"

func TestCaseHasName(t *testing.T) {
	if !(Case{Name: "n"}).HasName() {
		t.Fatal("expected")
	}
}
