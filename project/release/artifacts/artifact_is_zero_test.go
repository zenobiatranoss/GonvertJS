package artifacts

import "testing"

func TestArtifactIsZero(t *testing.T) {
	if !(Artifact{}).IsZero() {
		t.Fatal("expected")
	}
}
