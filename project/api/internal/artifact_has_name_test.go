package internal

import "testing"

func TestArtifactHasName(t *testing.T) {
	if !(Artifact{Name: "n"}).HasName() {
		t.Fatal("expected")
	}
}
