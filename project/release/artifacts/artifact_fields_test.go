package artifacts

import "testing"

func TestArtifactFields(t *testing.T) {
	a := Artifact{Name: "n", Version: "v", Path: "p"}
	if a.Path != "p" {
		t.Fatalf("%#v", a)
	}
}
