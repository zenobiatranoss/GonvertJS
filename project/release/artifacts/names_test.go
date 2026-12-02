package artifacts

import "testing"

func TestNames(t *testing.T) {
	if Names([]Artifact{{Name: "a"}})[0] != "a" {
		t.Fatal("bad")
	}
}
