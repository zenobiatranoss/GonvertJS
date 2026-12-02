package artifacts

import "testing"

func TestArtifactHasNameField(t *testing.T) {
	if !(Artifact{Name: "n"}).HasNameField() {
		t.Fatal("expected")
	}
}
