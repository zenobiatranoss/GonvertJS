package internal

import "testing"

func TestArtifactCount(t *testing.T) {
	if ArtifactCount([]Artifact{{}}) != 1 {
		t.Fatal("bad")
	}
}
