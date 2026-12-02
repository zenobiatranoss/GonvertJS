package artifacts

import "testing"

func TestManifest(t *testing.T) {
	var m Manifest
	m.Add(Artifact{Name: "go2js", Version: "1.0.0", Path: "bin/go2js"})
	if len(m.List()) != 1 {
		t.Fatal("expected artifact")
	}
}
