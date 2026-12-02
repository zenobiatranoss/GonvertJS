package internal

import "testing"

func TestArtifactName(t *testing.T) {
	a := Artifact{Name: "n"}
	if a.Name != "n" {
		t.Fatalf("%#v", a)
	}
}
