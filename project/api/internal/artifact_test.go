package internal

import "testing"

func TestArtifact(t *testing.T) {
	a := Artifact{Stage: StageEmit, Name: "out.js", Data: []byte("x")}
	if a.Stage != StageEmit || a.Name != "out.js" {
		t.Fatalf("unexpected: %#v", a)
	}
}
