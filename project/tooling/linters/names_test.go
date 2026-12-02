package linters

import "testing"

func TestNames(t *testing.T) {
	if Names([]Rule{{Name: "r"}})[0] != "r" {
		t.Fatal("bad")
	}
}
