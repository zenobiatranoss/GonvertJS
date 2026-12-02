package artifacts

import "testing"

func TestArtifactPath(t *testing.T) {
	a := Artifact{Path: "p"}
	if a.Path != "p" {
		t.Fatalf("%#v", a)
	}
}
