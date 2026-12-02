package flaketriage

import "testing"

func TestFlakeHasTestName(t *testing.T) {
	if !(Flake{TestName: "n"}).HasTestName() {
		t.Fatal("expected")
	}
}
