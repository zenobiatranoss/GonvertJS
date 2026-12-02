package parser

import "testing"

func TestLocation(t *testing.T) {
	if Location(1, 2) != "1:2" {
		t.Fatal(Location(1, 2))
	}
}
