package internal

import "testing"

func TestArtifactNames(t *testing.T) {
	if ArtifactNames([]Artifact{{Name: "a"}})[0] != "a" {
		t.Fatal("bad")
	}
}
