package internal

import "testing"

func TestArtifactStage(t *testing.T) {
	a := Artifact{Stage: StageParse, Name: "ast"}
	if a.Stage != StageParse {
		t.Fatalf("%#v", a)
	}
}
