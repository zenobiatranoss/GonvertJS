package artifacts

import "testing"

func TestArtifact(t *testing.T) {
	a := Artifact{Name: "go2js", Version: "1.0.0", Path: "bin/go2js"}
	if a.Name == "" {
		t.Fatalf("%#v", a)
	}
}
