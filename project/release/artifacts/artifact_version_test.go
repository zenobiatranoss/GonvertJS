package artifacts

import "testing"

func TestArtifactVersion(t *testing.T) {
	a := Artifact{Version: "1"}
	if a.Version != "1" {
		t.Fatalf("%#v", a)
	}
}
