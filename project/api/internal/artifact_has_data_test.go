package internal

import "testing"

func TestArtifactHasData(t *testing.T) {
	if !(Artifact{Data: []byte{1}}).HasData() {
		t.Fatal("expected")
	}
}
