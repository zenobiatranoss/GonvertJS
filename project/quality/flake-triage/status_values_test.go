package flaketriage

import "testing"

func TestStatusValues(t *testing.T) {
	if StatusOpen == StatusFixed {
		t.Fatal("same")
	}
}
