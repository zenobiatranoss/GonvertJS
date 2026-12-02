package flaketriage

import "testing"

func TestReasons(t *testing.T) {
	if Reasons([]Flake{{Reason: "r"}})[0] != "r" {
		t.Fatal("bad")
	}
}
