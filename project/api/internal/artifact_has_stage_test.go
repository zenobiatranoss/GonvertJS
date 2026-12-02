package internal

import "testing"

func TestArtifactHasStage(t *testing.T) {
	if !(Artifact{Stage: StageParse}).HasStage() {
		t.Fatal("expected")
	}
}
