package artifacts

import "testing"

func TestManifestLen(t *testing.T) {
	var m Manifest
	m.Add(Artifact{})
	if len(m.List()) != 1 {
		t.Fatal("bad")
	}
}
