package artifacts

import "testing"

func TestArtifactHasPath(t *testing.T) {
	if !(Artifact{Path: "p"}).HasPath() {
		t.Fatal("expected")
	}
}
