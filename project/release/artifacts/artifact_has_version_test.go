package artifacts

import "testing"

func TestArtifactHasVersion(t *testing.T) {
	if !(Artifact{Version: "v1"}).HasVersion() {
		t.Fatal("expected")
	}
}
