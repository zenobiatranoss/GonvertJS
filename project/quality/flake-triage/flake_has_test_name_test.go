package flaketriage

import "testing"

func TestFlakeHasTestNameField(t *testing.T) {
	if !(Flake{TestName: "t"}).HasTestNameField() {
		t.Fatal("expected")
	}
}
